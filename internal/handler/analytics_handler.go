package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/repository"
)

type AnalyticsHandler struct {
	analyticsRepo repository.AnalyticsRepository
}

func NewAnalyticsHandler(analyticsRepo repository.AnalyticsRepository) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsRepo: analyticsRepo}
}

// GetTeamStats godoc
// @Summary Статистика команд (JOIN 3+ таблиц + агрегация)
// @Description Получить для каждой команды: название, количество участников, количество задач в статусе done за последние 7 дней
// @Tags analytics
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.TeamStats
// @Router /api/v1/analytics/team-stats [get]
func (h *AnalyticsHandler) GetTeamStats(c *gin.Context) {
	stats, err := h.analyticsRepo.GetTeamStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to get team stats",
		})
		return
	}

	if stats == nil {
		stats = []models.TeamStats{}
	}

	c.JSON(http.StatusOK, stats)
}

// GetTopCreators godoc
// @Summary Топ создателей задач (оконная функция)
// @Description Получить топ-3 пользователя по количеству созданных задач в каждой команде за месяц
// @Tags analytics
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.TopCreator
// @Router /api/v1/analytics/top-creators [get]
func (h *AnalyticsHandler) GetTopCreators(c *gin.Context) {
	creators, err := h.analyticsRepo.GetTopCreators(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to get top creators",
		})
		return
	}

	if creators == nil {
		creators = []models.TopCreator{}
	}

	c.JSON(http.StatusOK, creators)
}

// GetOrphanTasks godoc
// @Summary Задачи с невалидным assignee (валидация целостности)
// @Description Найти задачи, где assignee не является членом команды этой задачи
// @Tags analytics
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.OrphanTask
// @Router /api/v1/analytics/orphan-tasks [get]
func (h *AnalyticsHandler) GetOrphanTasks(c *gin.Context) {
	tasks, err := h.analyticsRepo.GetOrphanTasks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to get orphan tasks",
		})
		return
	}

	if tasks == nil {
		tasks = []models.OrphanTask{}
	}

	c.JSON(http.StatusOK, tasks)
}
