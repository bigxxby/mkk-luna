package service

import (
	"context"
	"testing"

	"github.com/bigxxby/mkk-luna/internal/config"
	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/repository/mocks"
)

func newTestAuthService(userRepo *mocks.MockUserRepository) AuthService {
	jwtCfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: 24,
	}
	return NewAuthService(userRepo, jwtCfg)
}

func TestRegister_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{
		ExistsByEmailFn: func(ctx context.Context, email string) (bool, error) {
			return false, nil
		},
		ExistsByUsernameFn: func(ctx context.Context, username string) (bool, error) {
			return false, nil
		},
		CreateFn: func(ctx context.Context, user *models.User) error {
			user.ID = 1
			return nil
		},
	}

	svc := newTestAuthService(userRepo)

	resp, err := svc.Register(context.Background(), models.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil {
		t.Fatal("expected response, got nil")
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
	if resp.User.ID != 1 {
		t.Errorf("expected user ID 1, got %d", resp.User.ID)
	}
	if resp.User.Username != "testuser" {
		t.Errorf("expected username testuser, got %s", resp.User.Username)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	userRepo := &mocks.MockUserRepository{
		ExistsByEmailFn: func(ctx context.Context, email string) (bool, error) {
			return true, nil
		},
	}

	svc := newTestAuthService(userRepo)

	_, err := svc.Register(context.Background(), models.RegisterRequest{
		Username: "testuser",
		Email:    "existing@example.com",
		Password: "password123",
	})

	if err != models.ErrUserAlreadyExists {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestRegister_DuplicateUsername(t *testing.T) {
	userRepo := &mocks.MockUserRepository{
		ExistsByEmailFn: func(ctx context.Context, email string) (bool, error) {
			return false, nil
		},
		ExistsByUsernameFn: func(ctx context.Context, username string) (bool, error) {
			return true, nil
		},
	}

	svc := newTestAuthService(userRepo)

	_, err := svc.Register(context.Background(), models.RegisterRequest{
		Username: "existinguser",
		Email:    "test@example.com",
		Password: "password123",
	})

	if err != models.ErrUserAlreadyExists {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	// Предварительно зарегистрируем пользователя для получения хеша пароля
	userRepo := &mocks.MockUserRepository{
		ExistsByEmailFn: func(ctx context.Context, email string) (bool, error) {
			return false, nil
		},
		ExistsByUsernameFn: func(ctx context.Context, username string) (bool, error) {
			return false, nil
		},
		CreateFn: func(ctx context.Context, user *models.User) error {
			user.ID = 1
			return nil
		},
	}

	svc := newTestAuthService(userRepo)

	// Регистрируем
	registerResp, err := svc.Register(context.Background(), models.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	// Настраиваем мок для логина
	registeredUser := registerResp.User
	registeredUser.PasswordHash = registerResp.User.PasswordHash
	userRepo.GetByEmailFn = func(ctx context.Context, email string) (*models.User, error) {
		// Нужно вернуть пользователя с хешем пароля
		// Для этого регистрируем заново и сохраняем хеш
		return nil, models.ErrUserNotFound
	}

	// Для корректного теста логина нужно сохранить хеш из регистрации
	// Переделаем:
	var savedUser *models.User
	userRepo.CreateFn = func(ctx context.Context, user *models.User) error {
		user.ID = 1
		savedUser = &models.User{
			ID:           user.ID,
			Username:     user.Username,
			Email:        user.Email,
			PasswordHash: user.PasswordHash,
		}
		return nil
	}

	_, err = svc.Register(context.Background(), models.RegisterRequest{
		Username: "testuser2",
		Email:    "test2@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	userRepo.GetByEmailFn = func(ctx context.Context, email string) (*models.User, error) {
		if savedUser != nil && email == savedUser.Email {
			return savedUser, nil
		}
		return nil, models.ErrUserNotFound
	}

	loginResp, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "test2@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loginResp.Token == "" {
		t.Error("expected non-empty token")
	}
}

func TestLogin_InvalidCredentials(t *testing.T) {
	userRepo := &mocks.MockUserRepository{
		GetByEmailFn: func(ctx context.Context, email string) (*models.User, error) {
			return nil, models.ErrUserNotFound
		},
	}

	svc := newTestAuthService(userRepo)

	_, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "wrongpassword",
	})

	if err != models.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestValidateToken_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{
		ExistsByEmailFn: func(ctx context.Context, email string) (bool, error) {
			return false, nil
		},
		ExistsByUsernameFn: func(ctx context.Context, username string) (bool, error) {
			return false, nil
		},
		CreateFn: func(ctx context.Context, user *models.User) error {
			user.ID = 42
			return nil
		},
	}

	svc := newTestAuthService(userRepo)

	resp, err := svc.Register(context.Background(), models.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	userID, err := svc.ValidateToken(resp.Token)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if userID != 42 {
		t.Errorf("expected user ID 42, got %d", userID)
	}
}

func TestValidateToken_InvalidToken(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	svc := newTestAuthService(userRepo)

	_, err := svc.ValidateToken("invalid-token")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
}
