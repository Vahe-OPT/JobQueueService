package worker

import (
	"context"
	"jobQueueService/internal/model"
	"jobQueueService/internal/worker/handlers"
	"log/slog"
	"net/http"
	"time"
)

type JobHandler interface {
	Execute(ctx context.Context, job *model.Job) error
}

// Dispatcher holds a map of jobType -> handler
// When a job comes in, it looks up the right handler and calls it.
type Dispatcher struct {
	// the key is "email","webhook" "report" and values handlers
	handlers map[string]JobHandler
}

func NewDispatcher(logger *slog.Logger) *Dispatcher {
	d := &Dispatcher{
		handlers: make(map[string]JobHandler),
	}
	client := &http.Client{Timeout: 5 * time.Second}

	// registering all known job types
	d.handlers[string(model.JobTypeEmail)] = handlers.NewEmailHandler(logger)
	d.handlers[string(model.JobTypeWebhook)] = handlers.NewWebHookHandler(client, logger)
	d.handlers[string(model.JobTypeReport)] = handlers.NewReportHandler(logger)

	return d
}

// looks up the right handler by type and calls it
func (d *Dispatcher) Dispatch(ctx context.Context, job *model.Job) error {
	handler, ok := d.handlers[job.Type]
	if !ok {
		return nil
	}
	return handler.Execute(ctx, job)
}
