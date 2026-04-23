package worker

//   - runs independently alongside the Pool
//   - every 30s calls RecoverStaleLocks
//   - rescues jobs that were locked by a crashed worker

import (
	"context"
	"jobQueueService/internal/service"
	"log/slog"
	"time"
)

type Schedular struct {
	workerService service.WorkerService
	logger        *slog.Logger
}

func NewSchedular(ws service.WorkerService, logger *slog.Logger) *Schedular {
	return &Schedular{
		workerService: ws,
		logger:        logger,
	}
}

// Start runs a background scheduler loop
// And recovers them by releasing lock solder than the given threshold
// This ensures jobs from crashed or stuck workers are returned
// Back to the queue and can be processed again
// The loop stops gracefully when the context is canceled

func (s *Schedular) Start(ctx context.Context) {
	// the same logic like in Poller infinite loop but for schedular
	// it will run every 30 seconds
	for {
		if ctx.Err() != nil {
			s.logger.Info("Schedular stopped")
			return
		}
		if err := s.workerService.RecoverStaleLocks(ctx, 5*time.Minute); err != nil {
			s.logger.Error("statte lock recovery failed", "error", err)
		}
		select {
		// It periodically (every 30s) scans for stale/abandoned jobs
		case <-time.After(30 * time.Second):
		case <-ctx.Done():
			return
		}
	}
}
