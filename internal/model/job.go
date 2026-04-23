package model

import (
	"time"

	// "go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCompleted JobStatus = "completed"
)

type JobType string

const (
	JobTypeEmail   JobType = "email"
	JobTypeWebhook JobType = "webhook"
	JobTypeReport  JobType = "report"
)

// {
//   "_id": ObjectId,
//   "type": "email | webhook | report",
//   "payload": { ... },
//   "status": "pending | running | failed | completed",
//   "priority": 1-5,
//   "attempts": 0,
//   "max_attempts": 5,
//   "run_at": ISODate,
//   "locked_by": "worker-id",
//   "locked_at": ISODate,
//   "last_error": "string",
//   "created_at": ISODate,
//   "updated_at": ISODate
// }

type Job struct {
	ID          bson.ObjectID          `bson:"_id" json:"id"`
	Type        string                 `bson:"type" json:"type"`
	Payload     map[string]interface{} `bson:"payload" json:"payload"`
	Status      JobStatus              `bson:"status" json:"status"`
	Priority    int                    `bson:"priority" json:"priority"`
	Attempts    int                    `bson:"attempts" json:"attempts"`
	MaxAttempts int                    `bson:"max_attempts" json:"max_attempts"`
	RunAt       time.Time              `bson:"run_at" json:"run_at"`
	LockedBy    string                 `bson:"locked_by,omitempty" json:"locked_by,omitempty"`
	LockedAt    *time.Time             `bson:"locked_at,omitempty" json:"locked_at,omitempty"`
	LastError   string                 `bson:"last_error,omitempty" json:"last_error,omitempty"`
	CreatedAt   time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time              `bson:"updated_at" json:"updated_at"`
}
