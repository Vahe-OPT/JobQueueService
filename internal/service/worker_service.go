package service

import (
	"context"
	"jobQueueService/internal/metrics"

	// "filippo.io/edwards25519/field"
	"fmt"
	"jobQueueService/internal/model"
	"jobQueueService/internal/repository"
	"log/slog"
	"math"
	"sync"
	"time"

	// "go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// The Worker Part
// 1.fetching and locking
// 2. mark as completed
// 3. mark as fauled

type WorkerService interface {
	FetchAndLockJob(ctx context.Context, workerId string) (*model.Job, error)
	MarkCompleted(ctx context.Context, jobId bson.ObjectID) error
	MarkFailed(ctx context.Context, job *model.Job, errMsg string) error
	RecoverStaleLocks(ctx context.Context, lockTimeout time.Duration) error
}

type workerService struct {
	repo   repository.JobRepository
	logger *slog.Logger
	mu     sync.Mutex
}

// constructor of worker
func NewWorkerService(repo repository.JobRepository, logger *slog.Logger) WorkerService {
	return &workerService{
		repo:   repo,
		logger: logger,
	}
}

func (s *workerService) FetchAndLockJob(ctx context.Context, workerId string) (*model.Job, error) {
	job, err := s.repo.LockAndFetch(ctx, workerId)
	if err != nil {
		return nil, err
	}
	return job, nil
}

func (s *workerService) MarkCompleted(ctx context.Context, jobId bson.ObjectID) error {
	metrics.Global.JobsProcessed.Add(1)
	now := time.Now()
	err := s.repo.UpdateFields(ctx, jobId, map[string]interface{}{
		"status":     model.JobStatusCompleted,
		"updated_at": now,
		"locked_by":  "",
		"locked_at":  nil,
	})
	if err != nil {
		return err
	}
	return nil
}

// when job fails during the processing and here will be 2 cases(marked as failed or retired)
func (s *workerService) MarkFailed(ctx context.Context, job *model.Job, errMsg string) error {
	metrics.Global.JobsFailed.Add(1)
	now := time.Now()
	job.Attempts++
	if job.Attempts < job.MaxAttempts {
		// instead of retrying immediately, we set to retry by time ,
		backoff := time.Duration(math.Pow(2, float64(job.Attempts))) * time.Second
		nextRunAt := now.Add(backoff)
		// and run it later and updating db
		err := s.repo.UpdateFields(ctx, job.ID, map[string]interface{}{
			"status":     model.JobStatusPending,
			"run_at":     nextRunAt,
			"updated_at": now,
			"attempts":   job.Attempts,
			"last_error": errMsg,
			"locked_by":  "",
			"locked_at":  nil,
		})
		fmt.Println(err)
		if err != nil {
			return err
		}
	} else {
		// and failed case
		err := s.repo.UpdateFields(ctx, job.ID, map[string]interface{}{
			"status":     model.JobStatusFailed,
			"locked_at":  nil,
			"attempts":   job.Attempts,
			"last_error": errMsg,
			"updated_at": now,
			"locked_by":  "",
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Find jobs that were locked by a worker that probably crashed, and make them runnable again
func (s *workerService) RecoverStaleLocks(ctx context.Context, lockTimeout time.Duration) error {
	// unlock happens if function returns early (due to error)
	s.mu.Lock()
	defer s.mu.Unlock()
	// like any job before this moment considered as state stale like too old for processing
	staleThreshold := time.Now().Add(-lockTimeout)
	s.logger.Info("stale lock recovery would reset jobs locked before", "threshold", staleThreshold)
	if err := s.repo.RecoverStaleLocks(ctx, staleThreshold); err != nil {
		s.logger.Error("failed to recover stale locks", "error", err)
		return err
	}
	s.logger.Info("stale lock recovery completed")
	return nil
}
