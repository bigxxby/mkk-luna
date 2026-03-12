package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/repository"
)

type TeamService interface {
	CreateTeam(ctx context.Context, userID uint64, req models.CreateTeamRequest) (*models.Team, error)
	GetUserTeams(ctx context.Context, userID uint64) ([]models.TeamWithRole, error)
	InviteUser(ctx context.Context, teamID uint64, inviterID uint64, req models.InviteRequest) error
}

type teamService struct {
	teamRepo repository.TeamRepository
	userRepo repository.UserRepository
	emailSvc EmailService
}

func NewTeamService(teamRepo repository.TeamRepository, userRepo repository.UserRepository, emailSvc EmailService) TeamService {
	return &teamService{
		teamRepo: teamRepo,
		userRepo: userRepo,
		emailSvc: emailSvc,
	}
}

func (s *teamService) CreateTeam(ctx context.Context, userID uint64, req models.CreateTeamRequest) (*models.Team, error) {
	desc := req.Description
	team := &models.Team{
		Name:      req.Name,
		CreatedBy: userID,
	}
	if desc != "" {
		team.Description = &desc
	}

	// Создаём команду и добавляем owner в одной транзакции
	if err := s.teamRepo.CreateTeamWithOwner(ctx, team, userID); err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	return team, nil
}

func (s *teamService) GetUserTeams(ctx context.Context, userID uint64) ([]models.TeamWithRole, error) {
	return s.teamRepo.GetUserTeams(ctx, userID)
}

func (s *teamService) InviteUser(ctx context.Context, teamID uint64, inviterID uint64, req models.InviteRequest) error {
	// Проверяем, что приглашающий — owner или admin
	role, err := s.teamRepo.GetMemberRole(ctx, teamID, inviterID)
	if err != nil {
		if errors.Is(err, models.ErrNotTeamMember) {
			return models.ErrForbidden
		}
		return fmt.Errorf("failed to get member role: %w", err)
	}
	if role != "owner" && role != "admin" {
		return models.ErrForbidden
	}

	// Проверяем, что приглашаемый пользователь существует
	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return models.ErrUserNotFound
		}
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Проверяем, что пользователь ещё не является членом
	isMember, err := s.teamRepo.IsMember(ctx, teamID, req.UserID)
	if err != nil {
		return fmt.Errorf("failed to check membership: %w", err)
	}
	if isMember {
		return models.ErrAlreadyMember
	}

	// Добавляем участника
	member := &models.TeamMember{
		TeamID: teamID,
		UserID: req.UserID,
		Role:   req.Role,
	}
	if err := s.teamRepo.AddMember(ctx, member); err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}

	// Отправляем уведомление (circuit breaker)
	team, _ := s.teamRepo.GetByID(ctx, teamID)
	teamName := "Unknown"
	if team != nil {
		teamName = team.Name
	}
	s.emailSvc.SendInvitation(ctx, user.Email, teamName)

	return nil
}
