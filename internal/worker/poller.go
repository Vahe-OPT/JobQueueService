package worker

import (
	"context"
	"jobQueueService/internal/service"
	"log/slog"
	"time"
)

type Poller struct {
	workerID      string
	workerService service.WorkerService
	dispatcher    *Dispatcher
	logger        *slog.Logger
}

func NewPoller(workerID string, ws service.WorkerService, d *Dispatcher, logger *slog.Logger) *Poller {
	return &Poller{
		workerID:      workerID,
		workerService: ws,
		dispatcher:    d,
		logger:        logger,
	}
}

func (p *Poller) Run(ctx context.Context) {
	// Here i will use infinite loop cause worker should continuosly look for jobs,process them
	for {
		if ctx.Err != nil {
			p.logger.Info("poller stopped", "worker_id", p.workerID)
			return
		}

		job, err := p.workerService.FetchAndLockJob(ctx, p.workerID)
		if err != nil {
			p.logger.Error("error fetching job", "worker_id", p.workerID, "error", err)
			time.Sleep(2 * time.Second)
			return
		}
		if job == nil {
			time.Sleep(2 * time.Second)
			continue
		}
		p.logger.Info("processing job ", "worker_id", p.workerID, "job_id", job.ID, "type", job.Type)

		err = p.dispatcher.Dispatch(ctx, job)
		if err != nil {
			p.logger.Error("job failed", "job_id", job.ID, "error", err)
			p.workerService.MarkFailed(ctx, job, err.Error())
		} else {
			p.workerService.MarkCompleted(ctx, job.ID)
		}
	}
}
