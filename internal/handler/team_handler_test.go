package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/bigxxby/mkk-luna/internal/middleware"
	"github.com/bigxxby/mkk-luna/internal/models"
)

// Mock TeamService
type mockTeamService struct {
	createTeamFn   func(ctx context.Context, userID uint64, req models.CreateTeamRequest) (*models.Team, error)
	getUserTeamsFn func(ctx context.Context, userID uint64) ([]models.TeamWithRole, error)
	inviteUserFn   func(ctx context.Context, teamID uint64, inviterID uint64, req models.InviteRequest) error
}

func (m *mockTeamService) CreateTeam(ctx context.Context, userID uint64, req models.CreateTeamRequest) (*models.Team, error) {
	return m.createTeamFn(ctx, userID, req)
}

func (m *mockTeamService) GetUserTeams(ctx context.Context, userID uint64) ([]models.TeamWithRole, error) {
	return m.getUserTeamsFn(ctx, userID)
}

func (m *mockTeamService) InviteUser(ctx context.Context, teamID uint64, inviterID uint64, req models.InviteRequest) error {
	return m.inviteUserFn(ctx, teamID, inviterID, req)
}

func setupTeamRouter(teamHandler *TeamHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Мок аутентификации — устанавливает user_id в контекст
	authMock := func(c *gin.Context) {
		c.Set(middleware.UserIDKey, uint64(1))
		c.Next()
	}

	group := r.Group("/api/v1")
	group.Use(authMock)
	{
		group.POST("/teams", teamHandler.CreateTeam)
		group.GET("/teams", teamHandler.GetUserTeams)
		group.POST("/teams/:id/invite", teamHandler.InviteUser)
	}
	return r
}

func TestTeamHandler_CreateTeam_Success(t *testing.T) {
	mockSvc := &mockTeamService{
		createTeamFn: func(ctx context.Context, userID uint64, req models.CreateTeamRequest) (*models.Team, error) {
			desc := req.Description
			return &models.Team{
				ID:          1,
				Name:        req.Name,
				Description: &desc,
				CreatedBy:   userID,
			}, nil
		},
	}
	handler := NewTeamHandler(mockSvc)
	router := setupTeamRouter(handler)

	body := `{"name":"Test Team","description":"A test team"}`
	req, _ := http.NewRequest("POST", "/api/v1/teams", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var team models.Team
	if err := json.Unmarshal(w.Body.Bytes(), &team); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if team.Name != "Test Team" {
		t.Errorf("expected name 'Test Team', got %s", team.Name)
	}
}

func TestTeamHandler_CreateTeam_BadRequest(t *testing.T) {
	mockSvc := &mockTeamService{}
	handler := NewTeamHandler(mockSvc)
	router := setupTeamRouter(handler)

	body := `{"name":""}`
	req, _ := http.NewRequest("POST", "/api/v1/teams", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestTeamHandler_GetUserTeams_Success(t *testing.T) {
	mockSvc := &mockTeamService{
		getUserTeamsFn: func(ctx context.Context, userID uint64) ([]models.TeamWithRole, error) {
			return []models.TeamWithRole{
				{Team: models.Team{ID: 1, Name: "Team 1"}, Role: "owner", MemberCount: 3},
				{Team: models.Team{ID: 2, Name: "Team 2"}, Role: "member", MemberCount: 5},
			}, nil
		},
	}
	handler := NewTeamHandler(mockSvc)
	router := setupTeamRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/teams", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var teams []models.TeamWithRole
	if err := json.Unmarshal(w.Body.Bytes(), &teams); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(teams) != 2 {
		t.Errorf("expected 2 teams, got %d", len(teams))
	}
}

func TestTeamHandler_InviteUser_Success(t *testing.T) {
	mockSvc := &mockTeamService{
		inviteUserFn: func(ctx context.Context, teamID uint64, inviterID uint64, req models.InviteRequest) error {
			return nil
		},
	}
	handler := NewTeamHandler(mockSvc)
	router := setupTeamRouter(handler)

	body := `{"user_id":2,"role":"member"}`
	req, _ := http.NewRequest("POST", "/api/v1/teams/1/invite", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestTeamHandler_InviteUser_Forbidden(t *testing.T) {
	mockSvc := &mockTeamService{
		inviteUserFn: func(ctx context.Context, teamID uint64, inviterID uint64, req models.InviteRequest) error {
			return models.ErrForbidden
		},
	}
	handler := NewTeamHandler(mockSvc)
	router := setupTeamRouter(handler)

	body := `{"user_id":2,"role":"member"}`
	req, _ := http.NewRequest("POST", "/api/v1/teams/1/invite", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", w.Code)
	}
}
