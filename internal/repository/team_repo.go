package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/bigxxby/mkk-luna/internal/models"
)

type TeamRepository interface {
	Create(ctx context.Context, team *models.Team) error
	CreateTeamWithOwner(ctx context.Context, team *models.Team, ownerID uint64) error
	GetByID(ctx context.Context, id uint64) (*models.Team, error)
	GetUserTeams(ctx context.Context, userID uint64) ([]models.TeamWithRole, error)
	AddMember(ctx context.Context, member *models.TeamMember) error
	GetMember(ctx context.Context, teamID, userID uint64) (*models.TeamMember, error)
	IsMember(ctx context.Context, teamID, userID uint64) (bool, error)
	GetMemberRole(ctx context.Context, teamID, userID uint64) (string, error)
}

type teamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) TeamRepository {
	return &teamRepository{db: db}
}

func (r *teamRepository) Create(ctx context.Context, team *models.Team) error {
	query := `INSERT INTO teams (name, description, created_by) VALUES (?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query, team.Name, team.Description, team.CreatedBy)
	if err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	team.ID = uint64(id)
	return nil
}

func (r *teamRepository) CreateTeamWithOwner(ctx context.Context, team *models.Team, ownerID uint64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Создаём команду
	result, err := tx.ExecContext(ctx, `INSERT INTO teams (name, description, created_by) VALUES (?, ?, ?)`,
		team.Name, team.Description, team.CreatedBy)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to create team: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to get team id: %w", err)
	}
	team.ID = uint64(id)

	// Добавляем создателя как owner
	_, err = tx.ExecContext(ctx, `INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, 'owner')`,
		team.ID, ownerID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to add owner: %w", err)
	}

	return tx.Commit()
}

func (r *teamRepository) GetByID(ctx context.Context, id uint64) (*models.Team, error) {
	query := `SELECT id, name, description, created_by, created_at, updated_at FROM teams WHERE id = ?`
	team := &models.Team{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&team.ID, &team.Name, &team.Description, &team.CreatedBy,
		&team.CreatedAt, &team.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, models.ErrTeamNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get team: %w", err)
	}
	return team, nil
}

func (r *teamRepository) GetUserTeams(ctx context.Context, userID uint64) ([]models.TeamWithRole, error) {
	query := `
		SELECT t.id, t.name, t.description, t.created_by, t.created_at, t.updated_at,
		       tm.role,
		       (SELECT COUNT(*) FROM team_members WHERE team_id = t.id) as member_count
		FROM teams t
		INNER JOIN team_members tm ON t.id = tm.team_id
		WHERE tm.user_id = ?
		ORDER BY t.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user teams: %w", err)
	}
	defer rows.Close()

	var teams []models.TeamWithRole
	for rows.Next() {
		var t models.TeamWithRole
		err := rows.Scan(
			&t.ID, &t.Name, &t.Description, &t.CreatedBy,
			&t.CreatedAt, &t.UpdatedAt, &t.Role, &t.MemberCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan team: %w", err)
		}
		teams = append(teams, t)
	}
	return teams, rows.Err()
}

func (r *teamRepository) AddMember(ctx context.Context, member *models.TeamMember) error {
	query := `INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query, member.TeamID, member.UserID, member.Role)
	if err != nil {
		return fmt.Errorf("failed to add team member: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	member.ID = uint64(id)
	return nil
}

func (r *teamRepository) GetMember(ctx context.Context, teamID, userID uint64) (*models.TeamMember, error) {
	query := `SELECT id, team_id, user_id, role, joined_at FROM team_members WHERE team_id = ? AND user_id = ?`
	member := &models.TeamMember{}
	err := r.db.QueryRowContext(ctx, query, teamID, userID).Scan(
		&member.ID, &member.TeamID, &member.UserID, &member.Role, &member.JoinedAt,
	)
	if err == sql.ErrNoRows {
		return nil, models.ErrNotTeamMember
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get team member: %w", err)
	}
	return member, nil
}

func (r *teamRepository) IsMember(ctx context.Context, teamID, userID uint64) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM team_members WHERE team_id = ? AND user_id = ?",
		teamID, userID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check membership: %w", err)
	}
	return count > 0, nil
}

func (r *teamRepository) GetMemberRole(ctx context.Context, teamID, userID uint64) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx,
		"SELECT role FROM team_members WHERE team_id = ? AND user_id = ?",
		teamID, userID,
	).Scan(&role)
	if err == sql.ErrNoRows {
		return "", models.ErrNotTeamMember
	}
	if err != nil {
		return "", fmt.Errorf("failed to get member role: %w", err)
	}
	return role, nil
}
