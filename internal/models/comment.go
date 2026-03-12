package models

import "time"

type TaskComment struct {
	ID        uint64    `json:"id" db:"id"`
	TaskID    uint64    `json:"task_id" db:"task_id"`
	UserID    uint64    `json:"user_id" db:"user_id"`
	Content   string    `json:"content" db:"content"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type TaskCommentWithUser struct {
	TaskComment
	Username string `json:"username" db:"username"`
}

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1"`
}
