package usecase

import (
	"context"
	"errors"

	"forum/internal/domain"
	"forum/internal/repository"
)

const (
	ReportReasonMaxLength     = 64
	ReportDetailMaxLength     = 500
	CodeReportActorInvalid    = "report.actor_invalid"
	CodeReportTargetInvalid   = "report.target_invalid"
	CodeReportTargetNotFound  = "report.target_not_found"
	CodeReportReasonInvalid   = "report.reason_invalid"
	CodeReportDuplicate       = "report.duplicate"
	CodeReportNotFound        = "report.not_found"
	CodeReportStatusInvalid   = "report.status_invalid"
	CodeReportAdminRequired   = "report.admin_required"
)

type ReportPostRepository interface {
	Find(context.Context, int64) (*domain.Post, error)
}

type ReportCommentRepository interface {
	FindByID(context.Context, int64) (*domain.Comment, error)
}

type ReportUsecase struct {
	tx          repository.TransactionRunner
	reportRepo  repository.ReportRepository
	postRepo    ReportPostRepository
	commentRepo ReportCommentRepository
}

func NewReportUsecase(
	tx repository.TransactionRunner,
	reportRepo repository.ReportRepository,
	postRepo ReportPostRepository,
	commentRepo ReportCommentRepository,
) *ReportUsecase {
	return &ReportUsecase{
		tx:          tx,
		reportRepo:  reportRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
	}
}

func checkReportActor(actor Actor) error {
	if actor.UserID <= 0 {
		return PermissionDenied(CodeReportActorInvalid, "无效的用户身份")
	}
	return nil
}

func checkReportAdmin(actor Actor) error {
	if !actor.IsAdmin {
		return PermissionDenied(CodeReportAdminRequired, "需要管理员权限")
	}
	return nil
}

type CreateReportCommand struct {
	TargetType domain.ReportTargetType
	TargetID   int64
	Reason     string
	Detail     string
}

// snapshotTarget resolves the reported content at submission time so moderators
// keep the context even if the target is later edited or removed.
func (u *ReportUsecase) snapshotTarget(
	ctx context.Context,
	actor Actor,
	command CreateReportCommand,
) (*domain.Report, error) {
	report := &domain.Report{
		TargetType:       command.TargetType,
		TargetID:         command.TargetID,
		Reason:           command.Reason,
		Detail:           command.Detail,
		ReporterID:       actor.UserID,
		ReporterUsername: actor.Username,
	}
	switch command.TargetType {
	case domain.ReportTargetPost:
		post, err := u.postRepo.Find(ctx, command.TargetID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NotFound(CodeReportTargetNotFound, "举报对象不存在")
		}
		if err != nil {
			return nil, err
		}
		report.SnapshotTitle = &post.Title
		report.SnapshotContent = post.Content
		report.SnapshotAuthorID = post.AuthorID
		report.SnapshotAuthorUsername = post.AuthorUsername
	case domain.ReportTargetComment:
		comment, err := u.commentRepo.FindByID(ctx, command.TargetID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NotFound(CodeReportTargetNotFound, "举报对象不存在")
		}
		if err != nil {
			return nil, err
		}
		if comment.Status != domain.CommentStatusPublished {
			return nil, NotFound(CodeReportTargetNotFound, "举报对象不存在")
		}
		report.SnapshotContent = comment.Content
		report.SnapshotAuthorID = comment.AuthorID
		report.SnapshotAuthorUsername = comment.AuthorUsername
	}
	return report, nil
}

func (u *ReportUsecase) Create(
	ctx context.Context,
	actor Actor,
	command CreateReportCommand,
) (*domain.Report, error) {
	if err := checkReportActor(actor); err != nil {
		return nil, err
	}
	if !command.TargetType.Valid() || command.TargetID <= 0 {
		return nil, Invalid(CodeReportTargetInvalid, "举报对象无效")
	}
	if command.Reason == "" {
		return nil, Invalid(CodeReportReasonInvalid, "举报理由不能为空")
	}
	var result *domain.Report
	err := u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		report, err := u.snapshotTarget(ctx, actor, command)
		if err != nil {
			return err
		}
		if err := u.reportRepo.LockReporter(ctx, actor.UserID); err != nil {
			return err
		}
		exists, err := u.reportRepo.ExistsPending(ctx, actor.UserID, command.TargetType, command.TargetID)
		if err != nil {
			return err
		}
		if exists {
			return Conflict(CodeReportDuplicate, "你已举报过该内容，请等待处理")
		}
		created, err := u.reportRepo.Add(ctx, *report)
		if err != nil {
			return err
		}
		result = created
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type ListAdminReportsQuery struct {
	Status     *domain.ReportStatus
	TargetType *domain.ReportTargetType
	TargetID   *int64
	Limit      int64
	Offset     int64
}

type ReportCommentSubject struct {
	SubjectType domain.CommentSubjectType
	SubjectKey  string
}

// ListAdmin returns reports with the subjects of comment targets attached so
// moderators can navigate to the live thread. Subjects survive moderation
// because comments are soft-deleted; missing rows are simply omitted.
func (u *ReportUsecase) ListAdmin(
	ctx context.Context,
	actor Actor,
	query ListAdminReportsQuery,
) (int64, []domain.Report, map[int64]ReportCommentSubject, error) {
	if err := checkReportAdmin(actor); err != nil {
		return 0, nil, nil, err
	}
	if query.Status != nil && !query.Status.Valid() {
		return 0, nil, nil, Invalid(CodeReportStatusInvalid, "举报状态无效")
	}
	if query.TargetType != nil && !query.TargetType.Valid() {
		return 0, nil, nil, Invalid(CodeReportTargetInvalid, "举报对象类型无效")
	}
	if query.TargetID != nil && *query.TargetID <= 0 {
		return 0, nil, nil, Invalid(CodeReportTargetInvalid, "举报对象 ID 必须为正整数")
	}
	total, items, err := u.reportRepo.ListAdmin(ctx, repository.ReportFilter{
		Status:     query.Status,
		TargetType: query.TargetType,
		TargetID:   query.TargetID,
	}, query.Limit, query.Offset)
	if err != nil {
		return 0, nil, nil, err
	}
	subjects := make(map[int64]ReportCommentSubject)
	for _, item := range items {
		if item.TargetType != domain.ReportTargetComment {
			continue
		}
		comment, err := u.commentRepo.FindByID(ctx, item.TargetID)
		if errors.Is(err, repository.ErrNotFound) {
			continue
		}
		if err != nil {
			return 0, nil, nil, err
		}
		subjects[item.ID] = ReportCommentSubject{
			SubjectType: comment.SubjectType,
			SubjectKey:  comment.SubjectKey,
		}
	}
	return total, items, subjects, nil
}

// Resolve moves a pending report to a terminal outcome. The first resolution
// wins; repeated calls on a resolved report keep the original record.
func (u *ReportUsecase) Resolve(
	ctx context.Context,
	actor Actor,
	id int64,
	status domain.ReportStatus,
) error {
	if err := checkReportAdmin(actor); err != nil {
		return err
	}
	if id <= 0 {
		return Invalid(CodeReportTargetInvalid, "举报 ID 必须为正整数")
	}
	if !status.Terminal() {
		return Invalid(CodeReportStatusInvalid, "举报状态只能标记为已处理或已驳回")
	}
	err := u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		return u.reportRepo.SetStatus(ctx, id, status, actor.UserID, actor.Username)
	})
	if errors.Is(err, repository.ErrNotFound) {
		return NotFound(CodeReportNotFound, "举报不存在或已被处理")
	}
	return err
}
