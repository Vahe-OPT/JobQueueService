package service

import (
	"context"
	"errors"
	"jobQueueService/internal/metrics"
	"jobQueueService/internal/model"
	"jobQueueService/internal/repository"
	"log/slog"
	"time"

	// "go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// the create job request
type CreateJobRequest struct {
	Type        model.JobType          `json:"type"`
	Payload     map[string]interface{} `json:"payload"`
	Priority    int                    `json:"priority"`
	MaxAttempts int                    `json:"max_attempts"`
	RunAt       *time.Time             `json:"run_at,omitempty"`
}

type ListJobsRequest struct {
	Type        *model.JobType   `json:"type,omitempty"`
	Status      *model.JobStatus `json:"status,omitempty"`
	Priority    *int             `json:"priority,omitempty"`
	MaxAttempts *int             `json:"max_attempts,omitempty"`
	Page        int              `json:"page"`
	Limit       int              `json:"limit"`
}

// as my service shouldnt depend on mongodb directly
// and talking to repository
type JobService interface {
	CreateJob(ctx context.Context, req CreateJobRequest) (*model.Job, error)
	GetJobByID(ctx context.Context, id bson.ObjectID) (*model.Job, error)
	ListJobs(ctx context.Context, req ListJobsRequest) ([]model.Job, error)
	CancelJob(ctx context.Context, id bson.ObjectID) error
}
type jobService struct {
	repo   repository.JobRepository
	logger *slog.Logger
}

func NewJobService(repo repository.JobRepository, logger *slog.Logger) JobService {
	return &jobService{
		repo:   repo,
		logger: logger,
	}
}

// 1. Job creation
// 2. Job cancellation
// 3. Job completion
// 4. Failure handling
// 5. Retry with backoff
// 6. Fetch single job
// 7. List jobs
// 8. Stale lock recovery (optional but important)

// from api
func (s *jobService) CreateJob(ctx context.Context, req CreateJobRequest) (*model.Job, error) {
	metrics.Global.JobsCreated.Add(1)
	// validation, normalizing priority, maximum attempst of the
	if req.Type == "" {
		return nil, errors.New("Job type is required")
	}
	priority := req.Priority
	maxAttempts := req.MaxAttempts
	runAt := time.Now()

	if priority < 1 || priority > 5 {
		priority = 3
	}
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	if req.RunAt != nil {
		runAt = *req.RunAt
	}

	job := &model.Job{
		Type:        string(req.Type),
		Payload:     req.Payload,
		Priority:    priority,
		MaxAttempts: maxAttempts,
		RunAt:       runAt,
	}
	err := s.repo.Create(ctx, job)
	if err != nil {
		return nil, err
	}

	return job, nil
}

func (s *jobService) GetJobByID(ctx context.Context, id bson.ObjectID) (*model.Job, error) {
	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return job, nil
}

func (s *jobService) ListJobs(ctx context.Context, req ListJobsRequest) ([]model.Job, error) {

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 25
	}
	filter := repository.JobFilter{
		Type:        req.Type,
		Status:      req.Status,
		Priority:    req.Priority,
		MaxAttempts: req.MaxAttempts,
	}
	jobs, err := s.repo.List(ctx, filter)

	if err != nil {
		return nil, err
	}
	start := (req.Page - 1) * req.Limit
	end := start + req.Limit
	return jobs[start:end], nil
}

func (s *jobService) CancelJob(ctx context.Context, id bson.ObjectID) error {
	if err := s.repo.Cancel(ctx, id); err != nil {
		return err
	}
	return nil
}
