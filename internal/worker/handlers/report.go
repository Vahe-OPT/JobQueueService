package handlers

import (
	"context"
	// "jobQueueService/internal/logger"
	"jobQueueService/internal/model"
	"log/slog"
	"time"
)

type ReportHandler struct {
	logger *slog.Logger
}

func NewReportHandler(logger *slog.Logger) *ReportHandler {
	return &ReportHandler{logger: logger}
}

func (h *ReportHandler) Execute(ctx context.Context, job *model.Job) error {
	reportType, ok := job.Payload["report_type"].(string)
	if !ok {
		return nil
	}
	h.logger.Info("generating report.", "report_type", reportType, "job_id", job.ID)

	for i := 0; i < 5; i++ {
		if ctx.Err() != nil {
			h.logger.Error("Job cancelled", "job_id", job.ID)
			return ctx.Err()
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}
