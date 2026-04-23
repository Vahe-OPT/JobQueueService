package worker

import (
	"context"
	"fmt"
	"jobQueueService/internal/service"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

// concurrency engine

type Pool struct {
	workerCount   int
	workerService service.WorkerService
	dispatcher    *Dispatcher
	logger        *slog.Logger
}

func NewPool(count int, ws service.WorkerService, d *Dispatcher, logger *slog.Logger) *Pool {
	return &Pool{workerCount: count,
		workerService: ws,
		dispatcher:    d,
		logger:        logger,
	}
}

func (p *Pool) Start(ctx context.Context) {
	// creating cancelable context
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // making sure that all workers stop when function ends

	for i := 0; i < p.workerCount; i++ {
		workerID := fmt.Sprintf("worker-%d", i+1)
		poller := NewPoller(workerID, p.workerService, p.dispatcher, p.logger)

		// and this run worker in background concurrency(without blocking main thread)
		go poller.Run(ctx)
	}
	p.logger.Info("workers started", "count", p.workerCount)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	// wait until value arrives for quit channel
	<-quit // block here until shutdown signal is received
	p.logger.Info("shutdown signal received ,stopping workers")
}
