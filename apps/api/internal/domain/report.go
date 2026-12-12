package domain

import "time"

type ReportTargetType int16

const (
	ReportTargetPost ReportTargetType = iota
	ReportTargetComment
)

func (t ReportTargetType) Valid() bool {
	return t == ReportTargetPost || t == ReportTargetComment
}

type ReportStatus int16

const (
	ReportStatusPending ReportStatus = iota
	ReportStatusResolved
	ReportStatusDismissed
)

func (s ReportStatus) Valid() bool {
	return s == ReportStatusPending || s == ReportStatusResolved || s == ReportStatusDismissed
}

// Terminal reports can be reported again for the same target by the same user.
func (s ReportStatus) Terminal() bool {
	return s == ReportStatusResolved || s == ReportStatusDismissed
}

type Report struct {
	ID                     int64
	TargetType             ReportTargetType
	TargetID               int64
	Reason                 string
	Detail                 string
	ReporterID             int64
	ReporterUsername       string
	Status                 ReportStatus
	SnapshotTitle          *string
	SnapshotContent        string
	SnapshotAuthorID       int64
	SnapshotAuthorUsername string
	ResolverID             *int64
	ResolverUsername       *string
	ResolvedAt             *time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}
