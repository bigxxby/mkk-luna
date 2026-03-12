package mocks

import (
	"context"

	"github.com/bigxxby/mkk-luna/internal/models"
)

type MockTeamRepository struct {
	CreateFn              func(ctx context.Context, team *models.Team) error
	CreateTeamWithOwnerFn func(ctx context.Context, team *models.Team, ownerID uint64) error
	GetByIDFn             func(ctx context.Context, id uint64) (*models.Team, error)
	GetUserTeamsFn        func(ctx context.Context, userID uint64) ([]models.TeamWithRole, error)
	AddMemberFn           func(ctx context.Context, member *models.TeamMember) error
	GetMemberFn           func(ctx context.Context, teamID, userID uint64) (*models.TeamMember, error)
	IsMemberFn            func(ctx context.Context, teamID, userID uint64) (bool, error)
	GetMemberRoleFn       func(ctx context.Context, teamID, userID uint64) (string, error)
}

func (m *MockTeamRepository) Create(ctx context.Context, team *models.Team) error {
	return m.CreateFn(ctx, team)
}

func (m *MockTeamRepository) CreateTeamWithOwner(ctx context.Context, team *models.Team, ownerID uint64) error {
	if m.CreateTeamWithOwnerFn != nil {
		return m.CreateTeamWithOwnerFn(ctx, team, ownerID)
	}
	// Дефолтная реализация: создать + присвоить ID
	team.ID = 1
	return nil
}

func (m *MockTeamRepository) GetByID(ctx context.Context, id uint64) (*models.Team, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *MockTeamRepository) GetUserTeams(ctx context.Context, userID uint64) ([]models.TeamWithRole, error) {
	return m.GetUserTeamsFn(ctx, userID)
}

func (m *MockTeamRepository) AddMember(ctx context.Context, member *models.TeamMember) error {
	return m.AddMemberFn(ctx, member)
}

func (m *MockTeamRepository) GetMember(ctx context.Context, teamID, userID uint64) (*models.TeamMember, error) {
	return m.GetMemberFn(ctx, teamID, userID)
}

func (m *MockTeamRepository) IsMember(ctx context.Context, teamID, userID uint64) (bool, error) {
	return m.IsMemberFn(ctx, teamID, userID)
}

func (m *MockTeamRepository) GetMemberRole(ctx context.Context, teamID, userID uint64) (string, error) {
	return m.GetMemberRoleFn(ctx, teamID, userID)
}
