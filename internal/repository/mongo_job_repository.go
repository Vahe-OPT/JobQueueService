package repository

import (
	"context"
	"jobQueueService/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoDBJobRepository struct {
	collection *mongo.Collection
}

func NewMongoDBJobRepository(db *mongo.Database) *MongoDBJobRepository {
	return &MongoDBJobRepository{
		collection: db.Collection("jobs"),
	}
}

func (r *MongoDBJobRepository) Create(ctx context.Context, job *model.Job) error {
	now := time.Now()

	job.ID = bson.NewObjectID()
	job.Status = model.JobStatusPending
	job.CreatedAt = now
	job.UpdatedAt = now
	job.Attempts = 0
	if job.RunAt.IsZero() {
		job.RunAt = now
	}

	_, err := r.collection.InsertOne(ctx, job)
	return err
}

func (r *MongoDBJobRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.Job, error) {
	var job model.Job

	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&job)
	if err != nil {
		return nil, err
	}

	return &job, nil
}

func (r *MongoDBJobRepository) List(ctx context.Context, filter JobFilter) ([]model.Job, error) {
	query := bson.M{}

	if filter.Type != nil {
		query["type"] = *filter.Type
	}
	if filter.Status != nil {
		query["status"] = *filter.Status
	}
	if filter.Priority != nil {
		query["priority"] = *filter.Priority
	}
	if filter.MaxAttempts != nil {
		query["max_attempts"] = *filter.MaxAttempts
	}

	cursor, err := r.collection.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var jobs []model.Job
	if err := cursor.All(ctx, &jobs); err != nil {
		return nil, err
	}

	return jobs, nil
}

func (r *MongoDBJobRepository) Cancel(ctx context.Context, id bson.ObjectID) error {
	filter := bson.M{
		"_id": id,
		"status": bson.M{
			"$nin": []model.JobStatus{
				model.JobStatusCompleted,
				model.JobStatusFailed,
			},
		},
	}

	update := bson.M{
		"$set": bson.M{
			"status":     "cancelled",
			"updated_at": time.Now(),
			"last_error": "cancelled by user",
		},
	}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *MongoDBJobRepository) LockAndFetch(ctx context.Context, workerID string) (*model.Job, error) {
	now := time.Now()

	filter := bson.M{
		"status": model.JobStatusPending,
		"run_at": bson.M{"$lte": now},
	}

	update := bson.M{
		"$set": bson.M{
			"status":     model.JobStatusRunning,
			"locked_by":  workerID,
			"locked_at":  now,
			"updated_at": now,
		},
	}

	opts := options.FindOneAndUpdate().
		SetSort(bson.D{
			{Key: "priority", Value: -1},
			{Key: "run_at", Value: 1},
		}).SetReturnDocument(options.After)

	var job model.Job
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&job)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *MongoDBJobRepository) UpdateFields(ctx context.Context, id bson.ObjectID, fields map[string]interface{}) error {
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": fields},
	)
	return err
}

func (r *MongoDBJobRepository) RecoverStaleLocks(ctx context.Context, staleThreshold time.Time) error {
	filter := bson.M{
		"status":    model.JobStatusRunning,
		"locked_at": bson.M{"$lte": staleThreshold},
	}
	update := bson.M{
		"$set": bson.M{
			"status":     model.JobStatusPending,
			"locked_by":  "",
			"locked_at":  nil,
			"updated_at": time.Now(),
		},
	}
	_, err := r.collection.UpdateMany(ctx, filter, update)
	return err
}

func (r *MongoDBJobRepository) CreateIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "status", Value: 1},
				{Key: "priority", Value: -1},
				{Key: "run_at", Value: 1},
			},
		},
	})
	return err
}
