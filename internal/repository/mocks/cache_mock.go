package mocks

import (
	"context"
	"errors"
)

// MockCache реализует cache.Cache для unit-тестов
type MockCache struct {
	SetFn             func(ctx context.Context, key string, value interface{}) error
	GetFn             func(ctx context.Context, key string, dest interface{}) error
	DeleteFn          func(ctx context.Context, key string) error
	DeleteByPatternFn func(ctx context.Context, pattern string) error
	ExistsFn          func(ctx context.Context, key string) (bool, error)
}

func (m *MockCache) Set(ctx context.Context, key string, value interface{}) error {
	if m.SetFn != nil {
		return m.SetFn(ctx, key, value)
	}
	return nil
}

func (m *MockCache) Get(ctx context.Context, key string, dest interface{}) error {
	if m.GetFn != nil {
		return m.GetFn(ctx, key, dest)
	}
	return errors.New("cache miss")
}

func (m *MockCache) Delete(ctx context.Context, key string) error {
	if m.DeleteFn != nil {
		return m.DeleteFn(ctx, key)
	}
	return nil
}

func (m *MockCache) DeleteByPattern(ctx context.Context, pattern string) error {
	if m.DeleteByPatternFn != nil {
		return m.DeleteByPatternFn(ctx, pattern)
	}
	return nil
}

func (m *MockCache) Exists(ctx context.Context, key string) (bool, error) {
	if m.ExistsFn != nil {
		return m.ExistsFn(ctx, key)
	}
	return false, nil
}
