package service

import (
	"context"
	"testing"

	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/repository/mocks"
)

func TestCreateTeam_Success(t *testing.T) {
	teamRepo := &mocks.MockTeamRepository{
		CreateTeamWithOwnerFn: func(ctx context.Context, team *models.Team, ownerID uint64) error {
			team.ID = 1
			if ownerID != 1 {
				t.Errorf("expected ownerID 1, got %d", ownerID)
			}
			return nil
		},
	}
	userRepo := &mocks.MockUserRepository{}
	emailSvc := NewEmailService()

	svc := NewTeamService(teamRepo, userRepo, emailSvc)

	team, err := svc.CreateTeam(context.Background(), 1, models.CreateTeamRequest{
		Name:        "Test Team",
		Description: "A test team",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if team.ID != 1 {
		t.Errorf("expected team ID 1, got %d", team.ID)
	}
	if team.Name != "Test Team" {
		t.Errorf("expected team name 'Test Team', got %s", team.Name)
	}
}

func TestInviteUser_Success(t *testing.T) {
	teamRepo := &mocks.MockTeamRepository{
		GetMemberRoleFn: func(ctx context.Context, teamID, userID uint64) (string, error) {
			return "owner", nil
		},
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return false, nil
		},
		AddMemberFn: func(ctx context.Context, member *models.TeamMember) error {
			member.ID = 2
			return nil
		},
		GetByIDFn: func(ctx context.Context, id uint64) (*models.Team, error) {
			return &models.Team{ID: 1, Name: "Test Team"}, nil
		},
	}
	userRepo := &mocks.MockUserRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.User, error) {
			return &models.User{ID: id, Email: "invited@example.com"}, nil
		},
	}
	emailSvc := NewEmailService()

	svc := NewTeamService(teamRepo, userRepo, emailSvc)

	err := svc.InviteUser(context.Background(), 1, 1, models.InviteRequest{
		UserID: 2,
		Role:   "member",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestInviteUser_Forbidden_NotOwnerOrAdmin(t *testing.T) {
	teamRepo := &mocks.MockTeamRepository{
		GetMemberRoleFn: func(ctx context.Context, teamID, userID uint64) (string, error) {
			return "member", nil
		},
	}
	userRepo := &mocks.MockUserRepository{}
	emailSvc := NewEmailService()

	svc := NewTeamService(teamRepo, userRepo, emailSvc)

	err := svc.InviteUser(context.Background(), 1, 3, models.InviteRequest{
		UserID: 2,
		Role:   "member",
	})

	if err != models.ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestInviteUser_AlreadyMember(t *testing.T) {
	teamRepo := &mocks.MockTeamRepository{
		GetMemberRoleFn: func(ctx context.Context, teamID, userID uint64) (string, error) {
			return "owner", nil
		},
		IsMemberFn: func(ctx context.Context, teamID, userID uint64) (bool, error) {
			return true, nil
		},
	}
	userRepo := &mocks.MockUserRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.User, error) {
			return &models.User{ID: id}, nil
		},
	}
	emailSvc := NewEmailService()

	svc := NewTeamService(teamRepo, userRepo, emailSvc)

	err := svc.InviteUser(context.Background(), 1, 1, models.InviteRequest{
		UserID: 2,
		Role:   "member",
	})

	if err != models.ErrAlreadyMember {
		t.Fatalf("expected ErrAlreadyMember, got %v", err)
	}
}

func TestInviteUser_UserNotFound(t *testing.T) {
	teamRepo := &mocks.MockTeamRepository{
		GetMemberRoleFn: func(ctx context.Context, teamID, userID uint64) (string, error) {
			return "owner", nil
		},
	}
	userRepo := &mocks.MockUserRepository{
		GetByIDFn: func(ctx context.Context, id uint64) (*models.User, error) {
			return nil, models.ErrUserNotFound
		},
	}
	emailSvc := NewEmailService()

	svc := NewTeamService(teamRepo, userRepo, emailSvc)

	err := svc.InviteUser(context.Background(), 1, 1, models.InviteRequest{
		UserID: 999,
		Role:   "member",
	})

	if err != models.ErrUserNotFound {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}
