package handler

import (
	"net/http"
	"strconv"
	"time"

	"forum/internal/domain"
	"forum/internal/httpx"
	"forum/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func (h *reportHandler) RegisterAdminRoutes(router chi.Router) {
	router.Get("/", httpx.EH(h.listAdmin))
	router.Put("/{id}/status", httpx.EH(h.setStatus))
}

type adminReportResponse struct {
	ID                     int64      `json:"id"`
	TargetType             int16      `json:"targetType"`
	TargetID               int64      `json:"targetId"`
	CommentSubjectType     *int16     `json:"commentSubjectType"`
	CommentSubjectKey      *string    `json:"commentSubjectKey"`
	CommentPostID          *int64     `json:"commentPostId"`
	Reason                 string     `json:"reason"`
	Detail                 string     `json:"detail"`
	ReporterID             int64      `json:"reporterId"`
	ReporterUsername       string     `json:"reporterUsername"`
	Status                 int16      `json:"status"`
	SnapshotTitle          *string    `json:"snapshotTitle"`
	SnapshotContent        string     `json:"snapshotContent"`
	SnapshotAuthorID       int64      `json:"snapshotAuthorId"`
	SnapshotAuthorUsername string     `json:"snapshotAuthorUsername"`
	ResolverID             *int64     `json:"resolverId"`
	ResolverUsername       *string    `json:"resolverUsername"`
	ResolvedAt             *time.Time `json:"resolvedAt"`
	CreatedAt              time.Time  `json:"createdAt"`
	UpdatedAt              time.Time  `json:"updatedAt"`
}

func newAdminReportResponse(value domain.Report) adminReportResponse {
	return adminReportResponse{
		ID:                     value.ID,
		TargetType:             int16(value.TargetType),
		TargetID:               value.TargetID,
		Reason:                 value.Reason,
		Detail:                 value.Detail,
		ReporterID:             value.ReporterID,
		ReporterUsername:       value.ReporterUsername,
		Status:                 int16(value.Status),
		SnapshotTitle:          value.SnapshotTitle,
		SnapshotContent:        value.SnapshotContent,
		SnapshotAuthorID:       value.SnapshotAuthorID,
		SnapshotAuthorUsername: value.SnapshotAuthorUsername,
		ResolverID:             value.ResolverID,
		ResolverUsername:       value.ResolverUsername,
		ResolvedAt:             value.ResolvedAt,
		CreatedAt:              value.CreatedAt,
		UpdatedAt:              value.UpdatedAt,
	}
}

func (h *reportHandler) listAdmin(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	pagination, err := parsePagination(query, 20, 100)
	if err != nil {
		return err
	}
	listQuery := usecase.ListAdminReportsQuery{
		Limit:  pagination.Limit,
		Offset: pagination.Offset,
	}
	if values, ok := query["status"]; ok {
		if len(values) != 1 || values[0] == "" {
			return httpx.BadRequest("状态无效")
		}
		if values[0] != "all" {
			status, err := strconv.ParseInt(values[0], 10, 16)
			if err != nil || !domain.ReportStatus(status).Valid() {
				return httpx.BadRequest("状态无效")
			}
			reportStatus := domain.ReportStatus(status)
			listQuery.Status = &reportStatus
		}
	}
	if values, ok := query["target_type"]; ok {
		if len(values) != 1 || values[0] == "" {
			return httpx.BadRequest("举报对象类型无效")
		}
		targetType, err := strconv.ParseInt(values[0], 10, 16)
		if err != nil || !domain.ReportTargetType(targetType).Valid() {
			return httpx.BadRequest("举报对象类型无效")
		}
		reportTargetType := domain.ReportTargetType(targetType)
		listQuery.TargetType = &reportTargetType
	}
	if values, ok := query["target_id"]; ok {
		if len(values) != 1 {
			return httpx.BadRequest("举报对象 ID 必须为正整数")
		}
		id, err := strconv.ParseInt(values[0], 10, 64)
		if err != nil || id <= 0 {
			return httpx.BadRequest("举报对象 ID 必须为正整数")
		}
		listQuery.TargetID = &id
	}
	principal, _ := httpx.AuthenticatedPrincipal(r)
	total, items, subjects, err := h.reportUsecase.ListAdmin(
		r.Context(),
		actorFromPrincipal(principal),
		listQuery,
	)
	if err != nil {
		return transportError(err)
	}
	responses := make([]adminReportResponse, len(items))
	for i, item := range items {
		responses[i] = newAdminReportResponse(item)
		if subject, ok := subjects[item.ID]; ok {
			subjectType := int16(subject.SubjectType)
			responses[i].CommentSubjectType = &subjectType
			responses[i].CommentSubjectKey = &subject.SubjectKey
			if subject.SubjectType == domain.CommentSubjectPost {
				if postID, err := domain.PostIDFromCommentSubjectKey(subject.SubjectKey); err == nil {
					responses[i].CommentPostID = &postID
				}
			}
		}
	}
	render.JSON(w, r, page[adminReportResponse]{Total: total, Items: responses})
	return nil
}

type reportStatusInput struct {
	Status *domain.ReportStatus `json:"status" label:"举报状态" validate:"required"`
}

func (h *reportHandler) setStatus(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ParseParamPositiveInt(r, "id", "举报 ID")
	if err != nil {
		return err
	}
	input, err := httpx.Body[reportStatusInput](r)
	if err != nil {
		return err
	}
	principal, _ := httpx.AuthenticatedPrincipal(r)
	err = h.reportUsecase.Resolve(
		r.Context(),
		actorFromPrincipal(principal),
		id,
		*input.Status,
	)
	if err != nil {
		return transportError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
