package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/bigxxby/mkk-luna/internal/models"
)

// Mock AuthService для тестов хендлеров
type mockAuthService struct {
	registerFn func(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error)
	loginFn    func(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error)
	validateFn func(tokenString string) (uint64, error)
}

func (m *mockAuthService) Register(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
	return m.registerFn(ctx, req)
}

func (m *mockAuthService) Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
	return m.loginFn(ctx, req)
}

func (m *mockAuthService) ValidateToken(tokenString string) (uint64, error) {
	return m.validateFn(tokenString)
}

func setupRouter(authHandler *AuthHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/register", authHandler.Register)
	r.POST("/api/v1/login", authHandler.Login)
	return r
}

func TestAuthHandler_Register_Success(t *testing.T) {
	mockSvc := &mockAuthService{
		registerFn: func(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
			return &models.AuthResponse{
				Token: "test-token",
				User: models.User{
					ID:       1,
					Username: req.Username,
					Email:    req.Email,
				},
			}, nil
		},
	}
	handler := NewAuthHandler(mockSvc)
	router := setupRouter(handler)

	body := `{"username":"testuser","email":"test@example.com","password":"password123"}`
	req, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var resp models.AuthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp.Token != "test-token" {
		t.Errorf("expected token 'test-token', got %s", resp.Token)
	}
}

func TestAuthHandler_Register_BadRequest(t *testing.T) {
	mockSvc := &mockAuthService{}
	handler := NewAuthHandler(mockSvc)
	router := setupRouter(handler)

	// Пустое тело
	body := `{}`
	req, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestAuthHandler_Register_Conflict(t *testing.T) {
	mockSvc := &mockAuthService{
		registerFn: func(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
			return nil, models.ErrUserAlreadyExists
		},
	}
	handler := NewAuthHandler(mockSvc)
	router := setupRouter(handler)

	body := `{"username":"existing","email":"existing@example.com","password":"password123"}`
	req, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected status 409, got %d", w.Code)
	}
}

func TestAuthHandler_Login_Success(t *testing.T) {
	mockSvc := &mockAuthService{
		loginFn: func(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
			return &models.AuthResponse{
				Token: "login-token",
				User: models.User{
					ID:    1,
					Email: req.Email,
				},
			}, nil
		},
	}
	handler := NewAuthHandler(mockSvc)
	router := setupRouter(handler)

	body := `{"email":"test@example.com","password":"password123"}`
	req, _ := http.NewRequest("POST", "/api/v1/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestAuthHandler_Login_Unauthorized(t *testing.T) {
	mockSvc := &mockAuthService{
		loginFn: func(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
			return nil, models.ErrInvalidCredentials
		},
	}
	handler := NewAuthHandler(mockSvc)
	router := setupRouter(handler)

	body := `{"email":"test@example.com","password":"wrongpassword"}`
	req, _ := http.NewRequest("POST", "/api/v1/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", w.Code)
	}
}

func TestAuthHandler_Login_BadRequest(t *testing.T) {
	mockSvc := &mockAuthService{}
	handler := NewAuthHandler(mockSvc)
	router := setupRouter(handler)

	body := `{"email":"invalid"}`
	req, _ := http.NewRequest("POST", "/api/v1/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}
