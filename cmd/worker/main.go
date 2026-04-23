package main

// Worker entry point

// cmd/worker/main.go starts
//         ↓
// Pool spins up N goroutines (e.g. 5 workers)
//         ↓
// each worker runs its own Poller loop
//         ↓
// Poller asks MongoDB every N seconds:
// "give me a pending job where run_at <= now, sorted by priority DESC"
//         ↓
// findOneAndUpdate atomically locks the job
// sets status="running", locked_by="worker-3", locked_at=now
//         ↓
// Dispatcher checks job.Type
//         ↓
// routes to correct handler:
//   "email"   → handlers/email.go
//   "webhook" → handlers/webhook.go
//   "report"  → handlers/report.go
//         ↓
// handler executes the job
//         ↓
//   success?  → Service marks status="completed"
//   failure?  → Service checks attempts < max_attempts
//                   yes → reschedule with backoff, status="pending" again
//                   no  → status="failed"
//         ↓
// Repository updates job in MongoDB

import (
	"context"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"jobQueueService/internal/repository"
	"jobQueueService/internal/service"
	"jobQueueService/internal/worker"
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := godotenv.Load(); err != nil {
		logger.Error("error loading .env file", "error", err)
	}
	mongoURI := os.Getenv("MONGO_URI")
	workerCount := 5
	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		logger.Error("error connecting to MongoDB", "error", err)
		return
	}
	defer client.Disconnect(context.Background())
	db := client.Database("Jobs")

	// wiring dependencies
	repo := repository.NewMongoDBJobRepository(db)
	dispatcher := worker.NewDispatcher(logger)
	workerSvc := service.NewWorkerService(repo, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	schedular := worker.NewSchedular(workerSvc, logger)
	go schedular.Start(ctx)

	pool := worker.NewPool(workerCount, workerSvc, dispatcher, logger)
	pool.Start(ctx)
}
