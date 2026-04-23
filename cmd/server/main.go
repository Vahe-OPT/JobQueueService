package main

import (
	"context"
	"expvar"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"jobQueueService/internal/controller"
	"jobQueueService/internal/repository"
	"jobQueueService/internal/service"
	"log/slog"
	"os"
)

// Entry point — wires everything, starts HTTP server + worker poll

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err := godotenv.Load(); err != nil {
		logger.Error("error loading the env file", err)
		os.Exit(1)
	}

	mongoURI := os.Getenv("MONGO_URI")

	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		logger.Error("failed to connect to mongodb", "error", err)
		os.Exit(1)
	}
	// Defer closing the MongoDB connection to release resources and be sure app shited down
	defer client.Disconnect(context.Background())

	db := client.Database("Jobs")

	repo := repository.NewMongoDBJobRepository(db)
	if err := repo.CreateIndexes(context.Background()); err != nil {
		logger.Error("failed to create indexes", "error", err)
		os.Exit(1)
	}
	jobSvc := service.NewJobService(repo, logger)

	jobController := controller.NewJobController(jobSvc)

	r := gin.Default()
	r.GET("/metrics", gin.WrapH(expvar.Handler()))
	r.POST("/jobs", jobController.CreateJob)
	r.GET("/jobs/:id", jobController.GetJobByID)
	r.GET("/jobs", jobController.ListJobs)
	r.DELETE("/jobs/:id", jobController.CancelJob)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
}
