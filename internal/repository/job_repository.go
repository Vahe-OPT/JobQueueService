package repository

import (
	"context"
	"jobQueueService/internal/model"
	"time"

	// "go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type JobFilter struct {
	Type        *model.JobType
	Status      *model.JobStatus
	Priority    *int
	MaxAttempts *int
}

type JobRepository interface {
	Create(ctx context.Context, job *model.Job) error
	GetByID(ctx context.Context, id bson.ObjectID) (*model.Job, error)
	List(ctx context.Context, filter JobFilter) ([]model.Job, error)
	Cancel(ctx context.Context, id bson.ObjectID) error
	RecoverStaleLocks(ctx context.Context, staleThreshold time.Time) error
	LockAndFetch(ctx context.Context, workerID string) (*model.Job, error)
	UpdateFields(ctx context.Context, id bson.ObjectID, fields map[string]interface{}) error
	CreateIndexes(ctx context.Context) error
}
