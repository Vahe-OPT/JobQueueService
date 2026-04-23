package handlers

import (
	"context"
	"jobQueueService/internal/model"
	"log/slog"
	"time"
)

type EmailHandler struct {
	logger *slog.Logger
}

func NewEmailHandler(logger *slog.Logger) *EmailHandler {
	return &EmailHandler{logger: logger}
}

func (h *EmailHandler) Execute(ctx context.Context, job *model.Job) error {
	to, ok := job.Payload["to"].(string)
	if !ok {
		return nil
	}
	time.Sleep(200 * time.Millisecond)
	h.logger.Info("email sent", slog.String("to", to))
	return nil
}
