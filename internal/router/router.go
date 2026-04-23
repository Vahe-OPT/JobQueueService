package router

import (
	"jobQueueService/internal/controller"
	"jobQueueService/internal/middleware"

	"github.com/gin-gonic/gin"
)

// POST /jobs → Create a job
// GET /jobs/:id → Get job status
// GET /jobs → List jobs with filters (status, type, priority)
// DELETE /jobs/:id → Cancel

// Validation
// Context timeouts
// Pagination

func SetUpRouter(JobController *controller.JobController, jwtSecret string) *gin.Engine {
	r := gin.Default()

	jobs := r.Group("/jobs")
	jobs.Use(middleware.AuthMiddleware(jwtSecret))
	{
		jobs.GET("/jobs/:id", JobController.GetJobByID)
		jobs.POST("/jobs", JobController.CreateJob)
		jobs.GET("/jobs", JobController.ListJobs)
		jobs.DELETE("/jobs/:id", JobController.CancelJob)

	}
	return r
}
