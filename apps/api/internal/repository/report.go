package repository

import (
	"context"
	"database/sql"
	"time"

	"forum/.gen/main/public/model"
	"forum/.gen/main/public/table"
	"forum/internal/domain"

	. "github.com/go-jet/jet/v2/postgres"
)

type ReportFilter struct {
	Status     *domain.ReportStatus
	TargetType *domain.ReportTargetType
	TargetID   *int64
}

type ReportRepository interface {
	LockReporter(context.Context, int64) error
	ExistsPending(context.Context, int64, domain.ReportTargetType, int64) (bool, error)
	Add(context.Context, domain.Report) (*domain.Report, error)
	Find(context.Context, int64) (*domain.Report, error)
	ListAdmin(context.Context, ReportFilter, int64, int64) (int64, []domain.Report, error)
	SetStatus(context.Context, int64, domain.ReportStatus, int64, string) error
}

type reportRepository struct{ db *sql.DB }

func NewReportRepository(db *sql.DB) ReportRepository {
	return &reportRepository{db: db}
}

func reportFromModel(record model.Report) domain.Report {
	return domain.Report{
		ID:                     record.ID,
		TargetType:             domain.ReportTargetType(record.TargetType),
		TargetID:               record.TargetID,
		Reason:                 record.Reason,
		Detail:                 record.Detail,
		ReporterID:             record.ReporterID,
		ReporterUsername:       record.ReporterUsername,
		Status:                 domain.ReportStatus(record.Status),
		SnapshotTitle:          record.SnapshotTitle,
		SnapshotContent:        record.SnapshotContent,
		SnapshotAuthorID:       record.SnapshotAuthorID,
		SnapshotAuthorUsername: record.SnapshotAuthorUsername,
		ResolverID:             record.ResolverID,
		ResolverUsername:       record.ResolverUsername,
		ResolvedAt:             record.ResolvedAt,
		CreatedAt:              record.CreatedAt,
		UpdatedAt:              record.UpdatedAt,
	}
}

// LockReporter serializes duplicate checks and inserts for one reporter across
// service instances. The lock lasts until the usecase transaction ends.
func (r *reportRepository) LockReporter(ctx context.Context, reporterID int64) error {
	tx, err := requireTransaction(ctx, r.db)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended('report:' || $1::text, 0))`,
		reporterID,
	)
	return storageError(err, "report.LockReporter")
}

func (r *reportRepository) ExistsPending(
	ctx context.Context,
	reporterID int64,
	targetType domain.ReportTargetType,
	targetID int64,
) (exists bool, err error) {
	defer func() { err = storageError(err, "report.ExistsPending") }()
	var result struct{ Exists bool }
	stmt := SELECT(EXISTS(SELECT(table.Report.ID).
		FROM(table.Report).
		WHERE(table.Report.ReporterID.EQ(Int64(reporterID)).
			AND(table.Report.TargetType.EQ(Int16(int16(targetType)))).
			AND(table.Report.TargetID.EQ(Int64(targetID))).
			AND(table.Report.Status.EQ(Int16(int16(domain.ReportStatusPending)))))).AS("Exists"))
	if err := stmt.QueryContext(ctx, executor(ctx, r.db), &result); err != nil {
		return false, err
	}
	return result.Exists, nil
}

func (r *reportRepository) Add(ctx context.Context, input domain.Report) (result *domain.Report, err error) {
	defer func() { err = storageError(err, "report.Add") }()
	tx, err := requireTransaction(ctx, r.db)
	if err != nil {
		return nil, err
	}
	record := model.Report{
		TargetType:             int16(input.TargetType),
		TargetID:               input.TargetID,
		Reason:                 input.Reason,
		Detail:                 input.Detail,
		ReporterID:             input.ReporterID,
		ReporterUsername:       input.ReporterUsername,
		SnapshotTitle:          input.SnapshotTitle,
		SnapshotContent:        input.SnapshotContent,
		SnapshotAuthorID:       input.SnapshotAuthorID,
		SnapshotAuthorUsername: input.SnapshotAuthorUsername,
		Attr:                   "{}",
	}
	stmt := table.Report.
		INSERT(
			table.Report.TargetType,
			table.Report.TargetID,
			table.Report.Reason,
			table.Report.Detail,
			table.Report.ReporterID,
			table.Report.ReporterUsername,
			table.Report.SnapshotTitle,
			table.Report.SnapshotContent,
			table.Report.SnapshotAuthorID,
			table.Report.SnapshotAuthorUsername,
			table.Report.Attr,
		).
		MODEL(record).
		RETURNING(table.Report.AllColumns)
	if err := stmt.QueryContext(ctx, tx, &record); err != nil {
		return nil, err
	}
	converted := reportFromModel(record)
	return &converted, nil
}

func (r *reportRepository) Find(ctx context.Context, id int64) (result *domain.Report, err error) {
	defer func() { err = storageError(err, "report.Find") }()
	stmt := SELECT(table.Report.AllColumns).
		FROM(table.Report).
		WHERE(table.Report.ID.EQ(Int64(id)))
	var dest model.Report
	if err := stmt.QueryContext(ctx, executor(ctx, r.db), &dest); err != nil {
		return nil, err
	}
	converted := reportFromModel(dest)
	return &converted, nil
}

func (r *reportRepository) ListAdmin(
	ctx context.Context,
	filter ReportFilter,
	limit, offset int64,
) (total int64, items []domain.Report, err error) {
	defer func() { err = storageError(err, "report.ListAdmin") }()
	condition := Bool(true)
	if filter.Status != nil {
		condition = condition.AND(table.Report.Status.EQ(Int16(int16(*filter.Status))))
	}
	if filter.TargetType != nil {
		condition = condition.AND(table.Report.TargetType.EQ(Int16(int16(*filter.TargetType))))
	}
	if filter.TargetID != nil {
		condition = condition.AND(table.Report.TargetID.EQ(Int64(*filter.TargetID)))
	}
	var count struct{ Count int64 }
	if err := SELECT(COUNT(STAR)).FROM(table.Report).WHERE(condition).QueryContext(ctx, executor(ctx, r.db), &count); err != nil {
		return 0, nil, err
	}
	var dest []model.Report
	err = SELECT(table.Report.AllColumns).FROM(table.Report).WHERE(condition).
		ORDER_BY(table.Report.CreatedAt.DESC(), table.Report.ID.DESC()).
		LIMIT(limit).
		OFFSET(offset).
		QueryContext(ctx, executor(ctx, r.db), &dest)
	if err != nil {
		return 0, nil, err
	}
	items = make([]domain.Report, len(dest))
	for i, record := range dest {
		items[i] = reportFromModel(record)
	}
	return count.Count, items, nil
}

// SetStatus moves a pending report to a terminal state; reports already
// resolved keep their first outcome.
func (r *reportRepository) SetStatus(
	ctx context.Context,
	id int64,
	status domain.ReportStatus,
	resolverID int64,
	resolverUsername string,
) error {
	tx, err := requireTransaction(ctx, r.db)
	if err != nil {
		return err
	}
	now := TimestampzT(time.Now())
	stmt := table.Report.UPDATE(
		table.Report.Status,
		table.Report.ResolverID,
		table.Report.ResolverUsername,
		table.Report.ResolvedAt,
		table.Report.UpdatedAt,
	).SET(
		Int16(int16(status)),
		Int64(resolverID),
		String(resolverUsername),
		now,
		now,
	).WHERE(table.Report.ID.EQ(Int64(id)).
		AND(table.Report.Status.EQ(Int16(int16(domain.ReportStatusPending)))))
	result, err := stmt.ExecContext(ctx, tx)
	if err != nil {
		return storageError(err, "report.SetStatus")
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return storageError(err, "report.SetStatus")
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
