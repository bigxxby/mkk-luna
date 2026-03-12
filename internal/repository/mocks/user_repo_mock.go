package mocks

import (
	"context"

	"github.com/bigxxby/mkk-luna/internal/models"
)

type MockUserRepository struct {
	CreateFn           func(ctx context.Context, user *models.User) error
	GetByIDFn          func(ctx context.Context, id uint64) (*models.User, error)
	GetByEmailFn       func(ctx context.Context, email string) (*models.User, error)
	GetByUsernameFn    func(ctx context.Context, username string) (*models.User, error)
	ExistsByEmailFn    func(ctx context.Context, email string) (bool, error)
	ExistsByUsernameFn func(ctx context.Context, username string) (bool, error)
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	return m.CreateFn(ctx, user)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uint64) (*models.User, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return m.GetByEmailFn(ctx, email)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	return m.GetByUsernameFn(ctx, username)
}

func (m *MockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return m.ExistsByEmailFn(ctx, email)
}

func (m *MockUserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	return m.ExistsByUsernameFn(ctx, username)
}
