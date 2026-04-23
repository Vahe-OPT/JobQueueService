package controller

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"jobQueueService/internal/model"
	"jobQueueService/internal/service"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// POST /jobs → Create a job
// GET /jobs/:id → Get job status
// GET /jobs → List jobs with filters (status, type, priority)
// DELETE /jobs/:id → Cancel job

type JobController struct {
	jobService service.JobService
}

func NewJobController(jobService service.JobService) *JobController {
	return &JobController{
		jobService: jobService,
	}
}

func (c *JobController) CreateJob(ctx *gin.Context) {
	var request service.CreateJobRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
	defer cancel()

	job, err := c.jobService.CreateJob(reqCtx, request)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, job)
}

func (c *JobController) GetJobByID(ctx *gin.Context) {

	// Getting id form the url and converting it to mongo objectId
	id, err := bson.ObjectIDFromHex(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
	defer cancel()

	job, err := c.jobService.GetJobByID(reqCtx, id)
	if err == mongo.ErrNoDocuments {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "no job found with that id"})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, job)
}

func (c *JobController) ListJobs(ctx *gin.Context) {
	var request service.ListJobsRequest

	if t := ctx.Query("type"); t != "" {
		jobType := model.JobType(t)
		request.Type = &jobType
	}
	if s := ctx.Query("status"); s != "" {
		status := model.JobStatus(s)
		request.Status = &status
	}
	if p := ctx.Query("priority"); p != "" {
		priority, err := strconv.Atoi(p)
		if err == nil {
			request.Priority = &priority
		}
	}
	// pagination part
	page := ctx.GetInt("page")
	if page == 0 {
		page = 1
	}
	limit := ctx.GetInt("limit")
	if limit == 0 {
		limit = 10
	}
	request.Page = page
	request.Limit = limit

	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
	defer cancel()

	jobs, err := c.jobService.ListJobs(reqCtx, request)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":  jobs,
		"page":  request.Page,
		"limit": request.Limit,
		"count": len(jobs),
	})
}

func (c *JobController) CancelJob(ctx *gin.Context) {
	id, err := bson.ObjectIDFromHex(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), 5*time.Second)
	defer cancel()

	if err := c.jobService.CancelJob(reqCtx, id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "job cancelled!"})
}
