package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/bigxxby/mkk-luna/internal/middleware"
	"github.com/bigxxby/mkk-luna/internal/models"
)

// Mock AnalyticsRepository
type mockAnalyticsRepository struct {
	getTeamStatsFn   func(ctx context.Context) ([]models.TeamStats, error)
	getTopCreatorsFn func(ctx context.Context) ([]models.TopCreator, error)
	getOrphanTasksFn func(ctx context.Context) ([]models.OrphanTask, error)
}

func (m *mockAnalyticsRepository) GetTeamStats(ctx context.Context) ([]models.TeamStats, error) {
	return m.getTeamStatsFn(ctx)
}

func (m *mockAnalyticsRepository) GetTopCreators(ctx context.Context) ([]models.TopCreator, error) {
	return m.getTopCreatorsFn(ctx)
}

func (m *mockAnalyticsRepository) GetOrphanTasks(ctx context.Context) ([]models.OrphanTask, error) {
	return m.getOrphanTasksFn(ctx)
}

func setupAnalyticsRouter(analyticsHandler *AnalyticsHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	authMock := func(c *gin.Context) {
		c.Set(middleware.UserIDKey, uint64(1))
		c.Next()
	}

	group := r.Group("/api/v1/analytics")
	group.Use(authMock)
	{
		group.GET("/team-stats", analyticsHandler.GetTeamStats)
		group.GET("/top-creators", analyticsHandler.GetTopCreators)
		group.GET("/orphan-tasks", analyticsHandler.GetOrphanTasks)
	}
	return r
}

// --- GetTeamStats Tests ---

func TestAnalyticsHandler_GetTeamStats_Success(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getTeamStatsFn: func(ctx context.Context) ([]models.TeamStats, error) {
			return []models.TeamStats{
				{
					TeamID:        1,
					TeamName:      "Team Alpha",
					MemberCount:   5,
					DoneTasksWeek: 12,
				},
				{
					TeamID:        2,
					TeamName:      "Team Beta",
					MemberCount:   3,
					DoneTasksWeek: 7,
				},
			}, nil
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/team-stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var stats []models.TeamStats
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(stats) != 2 {
		t.Errorf("expected 2 stats, got %d", len(stats))
	}
}

func TestAnalyticsHandler_GetTeamStats_Empty(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getTeamStatsFn: func(ctx context.Context) ([]models.TeamStats, error) {
			return nil, nil
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/team-stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var stats []models.TeamStats
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(stats) != 0 {
		t.Errorf("expected empty stats, got %d", len(stats))
	}
}

func TestAnalyticsHandler_GetTeamStats_Error(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getTeamStatsFn: func(ctx context.Context) ([]models.TeamStats, error) {
			return nil, errors.New("db error")
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/team-stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}
}

// --- GetTopCreators Tests ---

func TestAnalyticsHandler_GetTopCreators_Success(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getTopCreatorsFn: func(ctx context.Context) ([]models.TopCreator, error) {
			return []models.TopCreator{
				{TeamID: 1, TeamName: "Team A", UserID: 1, Username: "alice", TaskCount: 10, RankInTeam: 1},
				{TeamID: 1, TeamName: "Team A", UserID: 2, Username: "bob", TaskCount: 8, RankInTeam: 2},
			}, nil
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/top-creators", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var creators []models.TopCreator
	if err := json.Unmarshal(w.Body.Bytes(), &creators); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(creators) != 2 {
		t.Errorf("expected 2 creators, got %d", len(creators))
	}
}

func TestAnalyticsHandler_GetTopCreators_Empty(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getTopCreatorsFn: func(ctx context.Context) ([]models.TopCreator, error) {
			return nil, nil
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/top-creators", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestAnalyticsHandler_GetTopCreators_Error(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getTopCreatorsFn: func(ctx context.Context) ([]models.TopCreator, error) {
			return nil, errors.New("db error")
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/top-creators", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}
}

// --- GetOrphanTasks Tests ---

func TestAnalyticsHandler_GetOrphanTasks_Success(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getOrphanTasksFn: func(ctx context.Context) ([]models.OrphanTask, error) {
			return []models.OrphanTask{
				{TaskID: 5, TaskTitle: "Orphan 1", TeamID: 1, TeamName: "Team A", AssigneeID: 99, AssigneeName: "ghost"},
			}, nil
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/orphan-tasks", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var tasks []models.OrphanTask
	if err := json.Unmarshal(w.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("expected 1 orphan task, got %d", len(tasks))
	}
}

func TestAnalyticsHandler_GetOrphanTasks_Empty(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getOrphanTasksFn: func(ctx context.Context) ([]models.OrphanTask, error) {
			return nil, nil
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/orphan-tasks", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestAnalyticsHandler_GetOrphanTasks_Error(t *testing.T) {
	mockRepo := &mockAnalyticsRepository{
		getOrphanTasksFn: func(ctx context.Context) ([]models.OrphanTask, error) {
			return nil, errors.New("db error")
		},
	}
	handler := NewAnalyticsHandler(mockRepo)
	router := setupAnalyticsRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/analytics/orphan-tasks", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}
}
