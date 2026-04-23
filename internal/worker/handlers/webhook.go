package handlers

import (
	"context"
	"fmt"
	"jobQueueService/internal/model"
	"log/slog"
	"net/http"
)

type WebHookHandler struct {
	// the http.client is a reusable http engine , not just for single request
	client *http.Client
	logger *slog.Logger
}

// constructor usage for being sure that object is always created correct
func NewWebHookHandler(client *http.Client, logger *slog.Logger) *WebHookHandler {
	return &WebHookHandler{
		client: client,
		logger: logger,
	}
}

func (h *WebHookHandler) Execute(ctx context.Context, job *model.Job) error {
	url, ok := job.Payload["url"].(string)
	if !ok {
		return nil
	}

	h.logger.Info("calling webhook...", "url", url, "job_id", job.ID)

	// if ctx is cancelled, the HTTP request also stops
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	// sending request
	response, err := h.client.Do(req)
	if err != nil {
		return err
	}
	// and always closing the body for avoid memory leak
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return fmt.Errorf("fail to call wbhook %d", response.StatusCode)
	}
	return nil
}
