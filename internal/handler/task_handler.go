package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/bigxxby/mkk-luna/internal/middleware"
	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/service"
)

type TaskHandler struct {
	taskService service.TaskService
}

func NewTaskHandler(taskService service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// CreateTask godoc
// @Summary Создать задачу
// @Tags tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateTaskRequest true "Данные задачи"
// @Success 201 {object} models.Task
// @Failure 400 {object} models.APIError
// @Failure 403 {object} models.APIError
// @Router /api/v1/tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
		return
	}

	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	task, err := h.taskService.CreateTask(c.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, models.ErrForbidden) {
			c.JSON(http.StatusForbidden, models.APIError{
				Code:    http.StatusForbidden,
				Message: "you must be a team member to create tasks",
			})
			return
		}
		if errors.Is(err, models.ErrAssigneeNotMember) {
			c.JSON(http.StatusBadRequest, models.APIError{
				Code:    http.StatusBadRequest,
				Message: "assignee is not a member of this team",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to create task",
		})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// ListTasks godoc
// @Summary Список задач с фильтрацией и пагинацией
// @Tags tasks
// @Produce json
// @Security BearerAuth
// @Param team_id query int false "ID команды"
// @Param status query string false "Статус задачи"
// @Param assignee_id query int false "ID назначенного"
// @Param priority query string false "Приоритет"
// @Param page query int false "Страница" default(1)
// @Param page_size query int false "Размер страницы" default(20)
// @Success 200 {object} models.TaskListResponse
// @Router /api/v1/tasks [get]
func (h *TaskHandler) ListTasks(c *gin.Context) {
	var filter models.TaskFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	response, err := h.taskService.ListTasks(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to list tasks",
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// UpdateTask godoc
// @Summary Обновить задачу
// @Tags tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID задачи"
// @Param request body models.UpdateTaskRequest true "Данные обновления"
// @Success 200 {object} models.Task
// @Failure 400 {object} models.APIError
// @Failure 403 {object} models.APIError
// @Failure 404 {object} models.APIError
// @Router /api/v1/tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
		return
	}

	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid task id",
		})
		return
	}

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	task, err := h.taskService.UpdateTask(c.Request.Context(), userID, taskID, req)
	if err != nil {
		if errors.Is(err, models.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, models.APIError{
				Code:    http.StatusNotFound,
				Message: "task not found",
			})
			return
		}
		if errors.Is(err, models.ErrForbidden) {
			c.JSON(http.StatusForbidden, models.APIError{
				Code:    http.StatusForbidden,
				Message: "you must be a team member to update tasks",
			})
			return
		}
		if errors.Is(err, models.ErrAssigneeNotMember) {
			c.JSON(http.StatusBadRequest, models.APIError{
				Code:    http.StatusBadRequest,
				Message: "assignee is not a member of this team",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to update task",
		})
		return
	}

	c.JSON(http.StatusOK, task)
}

// GetTaskHistory godoc
// @Summary История изменений задачи
// @Tags tasks
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID задачи"
// @Success 200 {array} models.TaskHistoryWithUser
// @Failure 400 {object} models.APIError
// @Router /api/v1/tasks/{id}/history [get]
func (h *TaskHandler) GetTaskHistory(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid task id",
		})
		return
	}

	history, err := h.taskService.GetTaskHistory(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to get task history",
		})
		return
	}

	if history == nil {
		history = []models.TaskHistoryWithUser{}
	}

	c.JSON(http.StatusOK, history)
}

// AddComment godoc
// @Summary Добавить комментарий к задаче
// @Tags tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID задачи"
// @Param request body models.CreateCommentRequest true "Комментарий"
// @Success 201 {object} models.TaskComment
// @Failure 400 {object} models.APIError
// @Router /api/v1/tasks/{id}/comments [post]
func (h *TaskHandler) AddComment(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
		return
	}

	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid task id",
		})
		return
	}

	var req models.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	comment, err := h.taskService.AddComment(c.Request.Context(), userID, taskID, req)
	if err != nil {
		if errors.Is(err, models.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, models.APIError{
				Code:    http.StatusNotFound,
				Message: "task not found",
			})
			return
		}
		if errors.Is(err, models.ErrForbidden) {
			c.JSON(http.StatusForbidden, models.APIError{
				Code:    http.StatusForbidden,
				Message: "you must be a team member to comment",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to add comment",
		})
		return
	}

	c.JSON(http.StatusCreated, comment)
}

// GetComments godoc
// @Summary Комментарии к задаче
// @Tags tasks
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID задачи"
// @Success 200 {array} models.TaskCommentWithUser
// @Router /api/v1/tasks/{id}/comments [get]
func (h *TaskHandler) GetComments(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid task id",
		})
		return
	}

	comments, err := h.taskService.GetComments(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to get comments",
		})
		return
	}

	if comments == nil {
		comments = []models.TaskCommentWithUser{}
	}

	c.JSON(http.StatusOK, comments)
}
