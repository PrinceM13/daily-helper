package handler

import (
	"net/http"
	"strconv"

	"github.com/PrinceM13/daily-helper/internal/domain"
	"github.com/PrinceM13/daily-helper/internal/ports"
	"github.com/gin-gonic/gin"
)

// TaskListResponse represents the response for listing tasks
type TaskListResponse struct {
	Data       []domain.Task `json:"data"`
	Page       int           `json:"page"`
	Limit      int           `json:"limit"`
	TotalCount int           `json:"totalCount"`
	TotalPages int           `json:"totalPages"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// MessageResponse represents a success message with data
type MessageResponse struct {
	Message string      `json:"message"`
	Data    domain.Task `json:"data"`
}

type TaskHandler struct {
	service ports.TaskService
}

func NewTaskHandler(s ports.TaskService) *TaskHandler {
	return &TaskHandler{service: s}
}

func (h *TaskHandler) RegisterRoutes(r *gin.Engine) {
	tasks := r.Group("/tasks")
	{
		tasks.GET("", h.GetTasks)
		tasks.GET("/:id", h.GetTaskByID)
		tasks.POST("", h.CreateTask) // Added POST endpoint
		tasks.PUT("/:id", h.UpdateTask)
		tasks.DELETE("/:id", h.DeleteTask)
	}
}

// GetTasks godoc
// @Summary      List tasks
// @Description  Get a paginated list of all tasks
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        page   query      int  false  "Page number" default(1)
// @Param        limit  query      int  false  "Items per page" default(10)
// @Success      200    {object}   TaskListResponse
// @Failure      500    {object}   ErrorResponse
// @Router       /tasks [get]
func (h *TaskHandler) GetTasks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	tasks, totalCount, err := h.service.ListTasks(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	totalPages := (totalCount + limit - 1) / limit

	c.JSON(http.StatusOK, TaskListResponse{
		Data:       tasks,
		Page:       page,
		Limit:      limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	})
}

// GetTaskByID godoc
// @Summary      Get a task
// @Description  Get a single task by ID
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  domain.Task
// @Failure      404  {object}  ErrorResponse
// @Router       /tasks/{id} [get]
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	task, err := h.service.RetrieveTaskByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

// CreateTask godoc
// @Summary      Create a new task
// @Description  Create a new task with title and optional completion status
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        task  body      domain.Task  true  "Task to create"
// @Success      201   {object}  domain.Task
// @Failure      400   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req struct {
		Title     *string `json:"title" binding:"required"`
		Completed *bool   `json:"completed"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default value for completed if not provided
	if req.Completed == nil {
		defaultCompleted := false
		req.Completed = &defaultCompleted
	}

	task := &domain.Task{
		Title:     req.Title,
		Completed: req.Completed,
	}

	createdTask, err := h.service.AddNewTask(task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdTask)
}

// UpdateTask godoc
// @Summary      Update a task
// @Description  Update an existing task's title or completion status
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "Task ID"
// @Param        task  body      domain.Task  true  "Task data to update"
// @Success      200   {object}  domain.Task
// @Failure      400   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Router       /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	var req struct {
		Title     *string `json:"title"`
		Completed *bool   `json:"completed"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := &domain.Task{
		ID:        id,
		Title:     req.Title,
		Completed: req.Completed,
	}

	updatedTask, err := h.service.ModifyTask(task)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedTask)
}

// DeleteTask godoc
// @Summary      Delete a task
// @Description  Delete a task by ID
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  MessageResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	deletedTask, err := h.service.RemoveTask(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "deleted",
		"data":    deletedTask,
	})
}
