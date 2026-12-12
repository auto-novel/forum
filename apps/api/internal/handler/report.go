package handler

import (
	"net/http"
	"strings"
	"time"

	"forum/internal/domain"
	"forum/internal/httpx"
	"forum/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type reportHandler struct{ reportUsecase *usecase.ReportUsecase }

func NewReportHandler(reportUsecase *usecase.ReportUsecase) *reportHandler {
	return &reportHandler{reportUsecase: reportUsecase}
}

func (h *reportHandler) RegisterRoutes(router chi.Router) {
	router.With(httpx.RequireMember).Post("/", httpx.EH(h.create))
}

type reportInput struct {
	TargetType *domain.ReportTargetType `json:"targetType" label:"举报对象类型" validate:"required"`
	TargetID   int64                   `json:"targetId" label:"举报对象 ID" validate:"required"`
	Reason     *string                 `json:"reason" label:"举报理由" validate:"required"`
	Detail     string                  `json:"detail" label:"补充说明"`
}

func validateReport(input reportInput) error {
	if !validText(*input.Reason, 1, usecase.ReportReasonMaxLength) {
		return httpx.BadRequest("举报理由长度需在 1 到 64 字之间")
	}
	if !validText(input.Detail, 0, usecase.ReportDetailMaxLength) {
		return httpx.BadRequest("补充说明过长")
	}
	return nil
}

type reportResponse struct {
	ID               int64     `json:"id"`
	TargetType       int16     `json:"targetType"`
	TargetID         int64     `json:"targetId"`
	Reason           string    `json:"reason"`
	Detail           string    `json:"detail"`
	ReporterID       int64     `json:"reporterId"`
	ReporterUsername string    `json:"reporterUsername"`
	Status           int16     `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
}

func newReportResponse(value domain.Report) reportResponse {
	return reportResponse{
		ID:               value.ID,
		TargetType:       int16(value.TargetType),
		TargetID:         value.TargetID,
		Reason:           value.Reason,
		Detail:           value.Detail,
		ReporterID:       value.ReporterID,
		ReporterUsername: value.ReporterUsername,
		Status:           int16(value.Status),
		CreatedAt:        value.CreatedAt,
	}
}

func (h *reportHandler) create(w http.ResponseWriter, r *http.Request) error {
	input, err := httpx.Body[reportInput](r)
	if err != nil {
		return err
	}
	if err := validateReport(input); err != nil {
		return err
	}
	principal, _ := httpx.AuthenticatedPrincipal(r)
	report, err := h.reportUsecase.Create(
		r.Context(),
		actorFromPrincipal(principal),
		usecase.CreateReportCommand{
			TargetType: *input.TargetType,
			TargetID:   input.TargetID,
			Reason:     strings.TrimSpace(*input.Reason),
			Detail:     input.Detail,
		},
	)
	if err != nil {
		return transportError(err)
	}
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, newReportResponse(*report))
	return nil
}
