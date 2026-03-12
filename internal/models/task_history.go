package models

import "time"

type TaskHistory struct {
	ID        uint64    `json:"id" db:"id"`
	TaskID    uint64    `json:"task_id" db:"task_id"`
	ChangedBy uint64    `json:"changed_by" db:"changed_by"`
	FieldName string    `json:"field_name" db:"field_name"`
	OldValue  *string   `json:"old_value" db:"old_value"`
	NewValue  *string   `json:"new_value" db:"new_value"`
	ChangedAt time.Time `json:"changed_at" db:"changed_at"`
}

type TaskHistoryWithUser struct {
	TaskHistory
	Username string `json:"username" db:"username"`
}
