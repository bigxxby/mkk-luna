package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/repository/mocks"
)

func newTestTaskService(taskRepo *mocks.MockTaskRepository, teamRepo *mocks.MockTeamRepository, cacheMock *mocks.MockCache) TaskService {
	return NewTaskService(taskRepo, teamRepo, cacheMock)
}

func TestCreateTask_Success(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		CreateFn: func(ctx context.Context, task *models.Task) error {
			task.ID = 1
			task.CreatedAt = time.Now()
			task.UpdatedAt = time.Now()
			return nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return true, nil
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	task, err := svc.CreateTask(context.Background(), 1, models.CreateTaskRequest{
		Title:       "Test Task",
		Description: "Description",
		TeamID:      1,
		Priority:    "high",
		DueDate:     "2026-12-31",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if task.ID != 1 {
		t.Errorf("expected task ID 1, got %d", task.ID)
	}
	if task.Title != "Test Task" {
		t.Errorf("expected title 'Test Task', got '%s'", task.Title)
	}
	if task.Priority != "high" {
		t.Errorf("expected priority 'high', got '%s'", task.Priority)
	}
	if task.DueDate == nil {
		t.Error("expected due date to be set")
	}
}

func TestCreateTask_NotMember(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return false, nil
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	_, err := svc.CreateTask(context.Background(), 1, models.CreateTaskRequest{
		Title:  "Task",
		TeamID: 1,
	})

	if !errors.Is(err, models.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestCreateTask_MemberCheckError(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return false, errors.New("db error")
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	_, err := svc.CreateTask(context.Background(), 1, models.CreateTaskRequest{
		Title:  "Task",
		TeamID: 1,
	})

	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestGetTask_Success(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			return &models.Task{ID: id, Title: "My Task"}, nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	task, err := svc.GetTask(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if task.Title != "My Task" {
		t.Errorf("expected 'My Task', got '%s'", task.Title)
	}
}

func TestUpdateTask_Success(t *testing.T) {
	existingTask := &models.Task{
		ID:       1,
		Title:    "Old Title",
		Status:   "todo",
		Priority: "medium",
		TeamID:   1,
	}
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			// Return a copy to avoid mutation issues
			cp := *existingTask
			return &cp, nil
		},
		UpdateFn: func(ctx context.Context, task *models.Task) error {
			return nil
		},
		AddHistoryFn: func(ctx context.Context, history *models.TaskHistory) error {
			return nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return true, nil
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	newTitle := "New Title"
	newStatus := "in_progress"
	task, err := svc.UpdateTask(context.Background(), 1, 1, models.UpdateTaskRequest{
		Title:  &newTitle,
		Status: &newStatus,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if task.Title != "New Title" {
		t.Errorf("expected 'New Title', got '%s'", task.Title)
	}
	if task.Status != "in_progress" {
		t.Errorf("expected status 'in_progress', got '%s'", task.Status)
	}
}

func TestUpdateTask_NotFound(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			return nil, models.ErrTaskNotFound
		},
	}
	teamRepo := &mocks.MockTeamRepository{}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	newTitle := "Nope"
	_, err := svc.UpdateTask(context.Background(), 1, 999, models.UpdateTaskRequest{
		Title: &newTitle,
	})

	if !errors.Is(err, models.ErrTaskNotFound) {
		t.Errorf("expected ErrTaskNotFound, got %v", err)
	}
}

func TestUpdateTask_NotMember(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			return &models.Task{ID: 1, TeamID: 1}, nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return false, nil
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	newTitle := "Nope"
	_, err := svc.UpdateTask(context.Background(), 1, 1, models.UpdateTaskRequest{
		Title: &newTitle,
	})

	if !errors.Is(err, models.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestListTasks_Success(t *testing.T) {
	teamID := uint64(1)
	taskRepo := &mocks.MockTaskRepository{
		ListFn: func(ctx context.Context, filter models.TaskFilter) ([]models.Task, int64, error) {
			return []models.Task{
				{ID: 1, Title: "Task 1"},
				{ID: 2, Title: "Task 2"},
			}, 2, nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{}
	cacheMock := &mocks.MockCache{} // Default Get returns "cache miss"

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	resp, err := svc.ListTasks(context.Background(), models.TaskFilter{
		TeamID:   &teamID,
		Page:     1,
		PageSize: 20,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}
	if len(resp.Tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(resp.Tasks))
	}
}

func TestListTasks_NoTeamID(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		ListFn: func(ctx context.Context, filter models.TaskFilter) ([]models.Task, int64, error) {
			return []models.Task{}, 0, nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	resp, err := svc.ListTasks(context.Background(), models.TaskFilter{
		Page:     1,
		PageSize: 20,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Total != 0 {
		t.Errorf("expected total 0, got %d", resp.Total)
	}
}

func TestGetTaskHistory_Success(t *testing.T) {
	oldVal := "todo"
	newVal := "done"
	taskRepo := &mocks.MockTaskRepository{
		GetHistoryFn: func(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error) {
			return []models.TaskHistoryWithUser{
				{
					TaskHistory: models.TaskHistory{
						ID:        1,
						TaskID:    taskID,
						FieldName: "status",
						OldValue:  &oldVal,
						NewValue:  &newVal,
					},
					Username: "admin",
				},
			}, nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	history, err := svc.GetTaskHistory(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(history) != 1 {
		t.Errorf("expected 1 history, got %d", len(history))
	}
}

func TestAddComment_Success(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			return &models.Task{ID: id, TeamID: 1}, nil
		},
		AddCommentFn: func(ctx context.Context, comment *models.TaskComment) error {
			comment.ID = 1
			comment.CreatedAt = time.Now()
			return nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return true, nil
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	comment, err := svc.AddComment(context.Background(), 1, 1, models.CreateCommentRequest{
		Content: "Test comment",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if comment.Content != "Test comment" {
		t.Errorf("expected 'Test comment', got '%s'", comment.Content)
	}
}

func TestAddComment_NotMember(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			return &models.Task{ID: id, TeamID: 1}, nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return false, nil
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	_, err := svc.AddComment(context.Background(), 1, 1, models.CreateCommentRequest{
		Content: "comment",
	})

	if !errors.Is(err, models.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestAddComment_TaskNotFound(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			return nil, models.ErrTaskNotFound
		},
	}
	teamRepo := &mocks.MockTeamRepository{}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	_, err := svc.AddComment(context.Background(), 1, 1, models.CreateCommentRequest{
		Content: "comment",
	})

	if !errors.Is(err, models.ErrTaskNotFound) {
		t.Errorf("expected ErrTaskNotFound, got %v", err)
	}
}

func TestGetComments_Success(t *testing.T) {
	taskRepo := &mocks.MockTaskRepository{
		GetCommentsFn: func(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error) {
			return []models.TaskCommentWithUser{
				{
					TaskComment: models.TaskComment{
						ID:      1,
						TaskID:  taskID,
						UserID:  1,
						Content: "Hello",
					},
					Username: "user1",
				},
			}, nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	comments, err := svc.GetComments(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(comments) != 1 {
		t.Errorf("expected 1 comment, got %d", len(comments))
	}
}

func TestUpdateTask_WithAssigneeAndDescription(t *testing.T) {
	existingTask := &models.Task{
		ID:       1,
		Title:    "Task",
		Status:   "todo",
		Priority: "low",
		TeamID:   1,
	}
	taskRepo := &mocks.MockTaskRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Task, error) {
			cp := *existingTask
			return &cp, nil
		},
		UpdateFn: func(ctx context.Context, task *models.Task) error {
			return nil
		},
		AddHistoryFn: func(ctx context.Context, history *models.TaskHistory) error {
			return nil
		},
	}
	teamRepo := &mocks.MockTeamRepository{
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return true, nil
		},
	}
	cacheMock := &mocks.MockCache{}

	svc := newTestTaskService(taskRepo, teamRepo, cacheMock)

	newDesc := "New description"
	newPriority := "high"
	assigneeID := uint64(5)
	newDueDate := "2026-06-15"
	task, err := svc.UpdateTask(context.Background(), 1, 1, models.UpdateTaskRequest{
		Description: &newDesc,
		Priority:    &newPriority,
		AssigneeID:  &assigneeID,
		DueDate:     &newDueDate,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if task.Priority != "high" {
		t.Errorf("expected priority 'high', got '%s'", task.Priority)
	}
	if task.Description == nil || *task.Description != "New description" {
		t.Error("expected description to be set")
	}
	if task.AssigneeID == nil || *task.AssigneeID != 5 {
		t.Error("expected assignee_id to be 5")
	}
	if task.DueDate == nil {
		t.Error("expected due date to be set")
	}
}
