package mocks

import (
	"context"

	"github.com/bigxxby/mkk-luna/internal/models"
)

type MockTaskRepository struct {
	CreateFn      func(ctx context.Context, task *models.Task) error
	GetByIDFn     func(ctx context.Context, id uint64) (*models.Task, error)
	UpdateFn      func(ctx context.Context, task *models.Task) error
	ListFn        func(ctx context.Context, filter models.TaskFilter) ([]models.Task, int64, error)
	AddHistoryFn  func(ctx context.Context, history *models.TaskHistory) error
	GetHistoryFn  func(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error)
	AddCommentFn  func(ctx context.Context, comment *models.TaskComment) error
	GetCommentsFn func(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error)
}

func (m *MockTaskRepository) Create(ctx context.Context, task *models.Task) error {
	return m.CreateFn(ctx, task)
}

func (m *MockTaskRepository) GetByID(ctx context.Context, id uint64) (*models.Task, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *MockTaskRepository) Update(ctx context.Context, task *models.Task) error {
	return m.UpdateFn(ctx, task)
}

func (m *MockTaskRepository) List(ctx context.Context, filter models.TaskFilter) ([]models.Task, int64, error) {
	return m.ListFn(ctx, filter)
}

func (m *MockTaskRepository) AddHistory(ctx context.Context, history *models.TaskHistory) error {
	return m.AddHistoryFn(ctx, history)
}

func (m *MockTaskRepository) GetHistory(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error) {
	return m.GetHistoryFn(ctx, taskID)
}

func (m *MockTaskRepository) AddComment(ctx context.Context, comment *models.TaskComment) error {
	return m.AddCommentFn(ctx, comment)
}

func (m *MockTaskRepository) GetComments(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error) {
	return m.GetCommentsFn(ctx, taskID)
}
