package models

import "time"

type Team struct {
	ID          uint64    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description *string   `json:"description" db:"description"`
	CreatedBy   uint64    `json:"created_by" db:"created_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type TeamMember struct {
	ID       uint64    `json:"id" db:"id"`
	TeamID   uint64    `json:"team_id" db:"team_id"`
	UserID   uint64    `json:"user_id" db:"user_id"`
	Role     string    `json:"role" db:"role"`
	JoinedAt time.Time `json:"joined_at" db:"joined_at"`
}

type CreateTeamRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Description string `json:"description"`
}

type InviteRequest struct {
	UserID uint64 `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required,oneof=admin member"`
}

type TeamWithRole struct {
	Team
	Role        string `json:"role" db:"role"`
	MemberCount int    `json:"member_count" db:"member_count"`
}

// TeamStats — статистика команды для сложных SQL-запросов
type TeamStats struct {
	TeamID        uint64 `json:"team_id" db:"team_id"`
	TeamName      string `json:"team_name" db:"team_name"`
	MemberCount   int    `json:"member_count" db:"member_count"`
	DoneTasksWeek int    `json:"done_tasks_week" db:"done_tasks_week"`
}
