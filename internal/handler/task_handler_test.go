package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bigxxby/mkk-luna/internal/middleware"
	"github.com/bigxxby/mkk-luna/internal/models"
)

// Mock TaskService
type mockTaskService struct {
	createTaskFn     func(ctx context.Context, userID uint64, req models.CreateTaskRequest) (*models.Task, error)
	getTaskFn        func(ctx context.Context, taskID uint64) (*models.Task, error)
	updateTaskFn     func(ctx context.Context, userID uint64, taskID uint64, req models.UpdateTaskRequest) (*models.Task, error)
	listTasksFn      func(ctx context.Context, filter models.TaskFilter) (*models.TaskListResponse, error)
	getTaskHistoryFn func(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error)
	addCommentFn     func(ctx context.Context, userID uint64, taskID uint64, req models.CreateCommentRequest) (*models.TaskComment, error)
	getCommentsFn    func(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error)
}

func (m *mockTaskService) CreateTask(ctx context.Context, userID uint64, req models.CreateTaskRequest) (*models.Task, error) {
	return m.createTaskFn(ctx, userID, req)
}

func (m *mockTaskService) GetTask(ctx context.Context, taskID uint64) (*models.Task, error) {
	return m.getTaskFn(ctx, taskID)
}

func (m *mockTaskService) UpdateTask(ctx context.Context, userID uint64, taskID uint64, req models.UpdateTaskRequest) (*models.Task, error) {
	return m.updateTaskFn(ctx, userID, taskID, req)
}

func (m *mockTaskService) ListTasks(ctx context.Context, filter models.TaskFilter) (*models.TaskListResponse, error) {
	return m.listTasksFn(ctx, filter)
}

func (m *mockTaskService) GetTaskHistory(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error) {
	return m.getTaskHistoryFn(ctx, taskID)
}

func (m *mockTaskService) AddComment(ctx context.Context, userID uint64, taskID uint64, req models.CreateCommentRequest) (*models.TaskComment, error) {
	return m.addCommentFn(ctx, userID, taskID, req)
}

func (m *mockTaskService) GetComments(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error) {
	return m.getCommentsFn(ctx, taskID)
}

func setupTaskRouter(taskHandler *TaskHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	authMock := func(c *gin.Context) {
		c.Set(middleware.UserIDKey, uint64(1))
		c.Next()
	}

	group := r.Group("/api/v1")
	group.Use(authMock)
	{
		group.POST("/tasks", taskHandler.CreateTask)
		group.GET("/tasks", taskHandler.ListTasks)
		group.PUT("/tasks/:id", taskHandler.UpdateTask)
		group.GET("/tasks/:id/history", taskHandler.GetTaskHistory)
		group.POST("/tasks/:id/comments", taskHandler.AddComment)
		group.GET("/tasks/:id/comments", taskHandler.GetComments)
	}
	return r
}

// --- CreateTask Tests ---

func TestTaskHandler_CreateTask_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &mockTaskService{
		createTaskFn: func(ctx context.Context, userID uint64, req models.CreateTaskRequest) (*models.Task, error) {
			return &models.Task{
				ID:        1,
				Title:     req.Title,
				Status:    "todo",
				Priority:  "medium",
				TeamID:    req.TeamID,
				CreatedBy: userID,
				CreatedAt: now,
				UpdatedAt: now,
			}, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"title":"New Task","team_id":1,"priority":"medium"}`
	req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var task models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if task.Title != "New Task" {
		t.Errorf("expected title 'New Task', got '%s'", task.Title)
	}
}

func TestTaskHandler_CreateTask_BadRequest(t *testing.T) {
	mockSvc := &mockTaskService{}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"title":""}`
	req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestTaskHandler_CreateTask_Forbidden(t *testing.T) {
	mockSvc := &mockTaskService{
		createTaskFn: func(ctx context.Context, userID uint64, req models.CreateTaskRequest) (*models.Task, error) {
			return nil, models.ErrForbidden
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"title":"Forbidden Task","team_id":1,"priority":"medium"}`
	req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d, body: %s", w.Code, w.Body.String())
	}
}

// --- ListTasks Tests ---

func TestTaskHandler_ListTasks_Success(t *testing.T) {
	mockSvc := &mockTaskService{
		listTasksFn: func(ctx context.Context, filter models.TaskFilter) (*models.TaskListResponse, error) {
			return &models.TaskListResponse{
				Tasks: []models.Task{
					{ID: 1, Title: "Task 1", Status: "todo"},
					{ID: 2, Title: "Task 2", Status: "done"},
				},
				Total:    2,
				Page:     1,
				PageSize: 20,
			}, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/tasks?team_id=1&status=todo&page=1&page_size=20", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp models.TaskListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}
}

// --- UpdateTask Tests ---

func TestTaskHandler_UpdateTask_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &mockTaskService{
		updateTaskFn: func(ctx context.Context, userID uint64, taskID uint64, req models.UpdateTaskRequest) (*models.Task, error) {
			title := "Updated Task"
			return &models.Task{
				ID:        taskID,
				Title:     title,
				Status:    "in_progress",
				Priority:  "high",
				TeamID:    1,
				CreatedBy: 1,
				CreatedAt: now,
				UpdatedAt: now,
			}, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"title":"Updated Task","status":"in_progress"}`
	req, _ := http.NewRequest("PUT", "/api/v1/tasks/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var task models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if task.Title != "Updated Task" {
		t.Errorf("expected title 'Updated Task', got '%s'", task.Title)
	}
}

func TestTaskHandler_UpdateTask_NotFound(t *testing.T) {
	mockSvc := &mockTaskService{
		updateTaskFn: func(ctx context.Context, userID uint64, taskID uint64, req models.UpdateTaskRequest) (*models.Task, error) {
			return nil, models.ErrTaskNotFound
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"title":"Nope"}`
	req, _ := http.NewRequest("PUT", "/api/v1/tasks/999", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestTaskHandler_UpdateTask_Forbidden(t *testing.T) {
	mockSvc := &mockTaskService{
		updateTaskFn: func(ctx context.Context, userID uint64, taskID uint64, req models.UpdateTaskRequest) (*models.Task, error) {
			return nil, models.ErrForbidden
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"title":"Nope"}`
	req, _ := http.NewRequest("PUT", "/api/v1/tasks/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestTaskHandler_UpdateTask_InvalidID(t *testing.T) {
	mockSvc := &mockTaskService{}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"title":"Nope"}`
	req, _ := http.NewRequest("PUT", "/api/v1/tasks/abc", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// --- GetTaskHistory Tests ---

func TestTaskHandler_GetTaskHistory_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &mockTaskService{
		getTaskHistoryFn: func(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error) {
			oldVal := "todo"
			newVal := "in_progress"
			return []models.TaskHistoryWithUser{
				{
					TaskHistory: models.TaskHistory{
						ID:        1,
						TaskID:    taskID,
						FieldName: "status",
						OldValue:  &oldVal,
						NewValue:  &newVal,
						ChangedBy: 1,
						ChangedAt: now,
					},
					Username: "testuser",
				},
			}, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/tasks/1/history", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var history []models.TaskHistoryWithUser
	if err := json.Unmarshal(w.Body.Bytes(), &history); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(history) != 1 {
		t.Errorf("expected 1 history entry, got %d", len(history))
	}
}

func TestTaskHandler_GetTaskHistory_EmptyList(t *testing.T) {
	mockSvc := &mockTaskService{
		getTaskHistoryFn: func(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error) {
			return nil, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/tasks/1/history", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var history []models.TaskHistoryWithUser
	if err := json.Unmarshal(w.Body.Bytes(), &history); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(history) != 0 {
		t.Errorf("expected empty history, got %d", len(history))
	}
}

func TestTaskHandler_GetTaskHistory_InvalidID(t *testing.T) {
	mockSvc := &mockTaskService{}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/tasks/abc/history", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// --- AddComment Tests ---

func TestTaskHandler_AddComment_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &mockTaskService{
		addCommentFn: func(ctx context.Context, userID uint64, taskID uint64, req models.CreateCommentRequest) (*models.TaskComment, error) {
			return &models.TaskComment{
				ID:        1,
				TaskID:    taskID,
				UserID:    userID,
				Content:   req.Content,
				CreatedAt: now,
			}, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"content":"This is a comment"}`
	req, _ := http.NewRequest("POST", "/api/v1/tasks/1/comments", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var comment models.TaskComment
	if err := json.Unmarshal(w.Body.Bytes(), &comment); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if comment.Content != "This is a comment" {
		t.Errorf("expected content 'This is a comment', got '%s'", comment.Content)
	}
}

func TestTaskHandler_AddComment_TaskNotFound(t *testing.T) {
	mockSvc := &mockTaskService{
		addCommentFn: func(ctx context.Context, userID uint64, taskID uint64, req models.CreateCommentRequest) (*models.TaskComment, error) {
			return nil, models.ErrTaskNotFound
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"content":"comment on missing task"}`
	req, _ := http.NewRequest("POST", "/api/v1/tasks/999/comments", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestTaskHandler_AddComment_BadRequest(t *testing.T) {
	mockSvc := &mockTaskService{}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	body := `{"content":""}`
	req, _ := http.NewRequest("POST", "/api/v1/tasks/1/comments", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d, body: %s", w.Code, w.Body.String())
	}
}

// --- GetComments Tests ---

func TestTaskHandler_GetComments_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &mockTaskService{
		getCommentsFn: func(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error) {
			return []models.TaskCommentWithUser{
				{
					TaskComment: models.TaskComment{
						ID:        1,
						TaskID:    taskID,
						UserID:    1,
						Content:   "First comment",
						CreatedAt: now,
					},
					Username: "testuser",
				},
			}, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/tasks/1/comments", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var comments []models.TaskCommentWithUser
	if err := json.Unmarshal(w.Body.Bytes(), &comments); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(comments) != 1 {
		t.Errorf("expected 1 comment, got %d", len(comments))
	}
}

func TestTaskHandler_GetComments_EmptyList(t *testing.T) {
	mockSvc := &mockTaskService{
		getCommentsFn: func(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error) {
			return nil, nil
		},
	}
	handler := NewTaskHandler(mockSvc)
	router := setupTaskRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/tasks/1/comments", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var comments []models.TaskCommentWithUser
	if err := json.Unmarshal(w.Body.Bytes(), &comments); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(comments) != 0 {
		t.Errorf("expected empty comments, got %d", len(comments))
	}
}
