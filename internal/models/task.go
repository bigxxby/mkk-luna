package models

import "time"

type Task struct {
	ID          uint64     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Description *string    `json:"description" db:"description"`
	Status      string     `json:"status" db:"status"`
	Priority    string     `json:"priority" db:"priority"`
	TeamID      uint64     `json:"team_id" db:"team_id"`
	AssigneeID  *uint64    `json:"assignee_id" db:"assignee_id"`
	CreatedBy   uint64     `json:"created_by" db:"created_by"`
	DueDate     *time.Time `json:"due_date" db:"due_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type CreateTaskRequest struct {
	Title       string  `json:"title" binding:"required,min=1,max=255"`
	Description string  `json:"description"`
	Priority    string  `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	TeamID      uint64  `json:"team_id" binding:"required"`
	AssigneeID  *uint64 `json:"assignee_id"`
	DueDate     string  `json:"due_date"`
}

type UpdateTaskRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=1,max=255"`
	Description *string `json:"description"`
	Status      *string `json:"status" binding:"omitempty,oneof=todo in_progress review done"`
	Priority    *string `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	AssigneeID  *uint64 `json:"assignee_id"`
	DueDate     *string `json:"due_date"`
}

type TaskFilter struct {
	TeamID     *uint64 `form:"team_id"`
	Status     *string `form:"status"`
	AssigneeID *uint64 `form:"assignee_id"`
	Priority   *string `form:"priority"`
	Page       int     `form:"page,default=1"`
	PageSize   int     `form:"page_size,default=20"`
}

func (f *TaskFilter) Offset() int {
	return (f.Page - 1) * f.PageSize
}

func (f *TaskFilter) Validate() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
}

type TaskListResponse struct {
	Tasks      []Task `json:"tasks"`
	Total      int64  `json:"total"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalPages int    `json:"total_pages"`
}

// TopCreator — для оконной функции: топ создателей задач в команде
type TopCreator struct {
	TeamID     uint64 `json:"team_id" db:"team_id"`
	TeamName   string `json:"team_name" db:"team_name"`
	UserID     uint64 `json:"user_id" db:"user_id"`
	Username   string `json:"username" db:"username"`
	TaskCount  int    `json:"task_count" db:"task_count"`
	RankInTeam int    `json:"rank_in_team" db:"rank_in_team"`
}

// OrphanTask — задачи, где assignee не является членом команды
type OrphanTask struct {
	TaskID       uint64 `json:"task_id" db:"task_id"`
	TaskTitle    string `json:"task_title" db:"task_title"`
	TeamID       uint64 `json:"team_id" db:"team_id"`
	TeamName     string `json:"team_name" db:"team_name"`
	AssigneeID   uint64 `json:"assignee_id" db:"assignee_id"`
	AssigneeName string `json:"assignee_name" db:"assignee_name"`
}
