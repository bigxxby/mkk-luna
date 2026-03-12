package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/bigxxby/mkk-luna/internal/middleware"
	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/service"
)

type TeamHandler struct {
	teamService service.TeamService
}

func NewTeamHandler(teamService service.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}

// CreateTeam godoc
// @Summary Создать команду
// @Tags teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateTeamRequest true "Данные команды"
// @Success 201 {object} models.Team
// @Failure 400 {object} models.APIError
// @Router /api/v1/teams [post]
func (h *TeamHandler) CreateTeam(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
		return
	}

	var req models.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	team, err := h.teamService.CreateTeam(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to create team",
		})
		return
	}

	c.JSON(http.StatusCreated, team)
}

// GetUserTeams godoc
// @Summary Список команд пользователя
// @Tags teams
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.TeamWithRole
// @Router /api/v1/teams [get]
func (h *TeamHandler) GetUserTeams(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
		return
	}

	teams, err := h.teamService.GetUserTeams(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to get teams",
		})
		return
	}

	if teams == nil {
		teams = []models.TeamWithRole{}
	}

	c.JSON(http.StatusOK, teams)
}

// InviteUser godoc
// @Summary Пригласить пользователя в команду
// @Tags teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID команды"
// @Param request body models.InviteRequest true "Данные приглашения"
// @Success 200 {object} map[string]string
// @Failure 400 {object} models.APIError
// @Failure 403 {object} models.APIError
// @Router /api/v1/teams/{id}/invite [post]
func (h *TeamHandler) InviteUser(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "unauthorized",
		})
		return
	}

	teamID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid team id",
		})
		return
	}

	var req models.InviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	if err := h.teamService.InviteUser(c.Request.Context(), teamID, userID, req); err != nil {
		if errors.Is(err, models.ErrForbidden) {
			c.JSON(http.StatusForbidden, models.APIError{
				Code:    http.StatusForbidden,
				Message: "insufficient permissions (only owner/admin can invite)",
			})
			return
		}
		if errors.Is(err, models.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, models.APIError{
				Code:    http.StatusNotFound,
				Message: "user not found",
			})
			return
		}
		if errors.Is(err, models.ErrAlreadyMember) {
			c.JSON(http.StatusConflict, models.APIError{
				Code:    http.StatusConflict,
				Message: "user is already a member of this team",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to invite user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user invited successfully"})
}
