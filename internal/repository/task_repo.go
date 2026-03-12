package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/bigxxby/mkk-luna/internal/models"
)

type TaskRepository interface {
	Create(ctx context.Context, task *models.Task) error
	GetByID(ctx context.Context, id uint64) (*models.Task, error)
	Update(ctx context.Context, task *models.Task) error
	List(ctx context.Context, filter models.TaskFilter) ([]models.Task, int64, error)
	AddHistory(ctx context.Context, history *models.TaskHistory) error
	GetHistory(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error)
	AddComment(ctx context.Context, comment *models.TaskComment) error
	GetComments(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error)
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, task *models.Task) error {
	query := `INSERT INTO tasks (title, description, status, priority, team_id, assignee_id, created_by, due_date) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		task.Title, task.Description, task.Status, task.Priority,
		task.TeamID, task.AssigneeID, task.CreatedBy, task.DueDate,
	)
	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	task.ID = uint64(id)
	return nil
}

func (r *taskRepository) GetByID(ctx context.Context, id uint64) (*models.Task, error) {
	query := `SELECT id, title, description, status, priority, team_id, assignee_id, created_by, due_date, created_at, updated_at 
	          FROM tasks WHERE id = ?`
	task := &models.Task{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.TeamID, &task.AssigneeID, &task.CreatedBy, &task.DueDate,
		&task.CreatedAt, &task.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, models.ErrTaskNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	return task, nil
}

func (r *taskRepository) Update(ctx context.Context, task *models.Task) error {
	query := `UPDATE tasks SET title = ?, description = ?, status = ?, priority = ?, 
	          assignee_id = ?, due_date = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query,
		task.Title, task.Description, task.Status, task.Priority,
		task.AssigneeID, task.DueDate, task.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}
	return nil
}

func (r *taskRepository) List(ctx context.Context, filter models.TaskFilter) ([]models.Task, int64, error) {
	var conditions []string
	var args []interface{}

	if filter.TeamID != nil {
		conditions = append(conditions, "team_id = ?")
		args = append(args, *filter.TeamID)
	}
	if filter.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *filter.Status)
	}
	if filter.AssigneeID != nil {
		conditions = append(conditions, "assignee_id = ?")
		args = append(args, *filter.AssigneeID)
	}
	if filter.Priority != nil {
		conditions = append(conditions, "priority = ?")
		args = append(args, *filter.Priority)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM tasks %s", whereClause)
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count tasks: %w", err)
	}

	// Get paginated results
	query := fmt.Sprintf(`SELECT id, title, description, status, priority, team_id, assignee_id, 
	                       created_by, due_date, created_at, updated_at 
	                       FROM tasks %s ORDER BY created_at DESC LIMIT ? OFFSET ?`, whereClause)
	args = append(args, filter.PageSize, filter.Offset())

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.TeamID, &t.AssigneeID, &t.CreatedBy, &t.DueDate,
			&t.CreatedAt, &t.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	return tasks, total, rows.Err()
}

func (r *taskRepository) AddHistory(ctx context.Context, history *models.TaskHistory) error {
	query := `INSERT INTO task_history (task_id, changed_by, field_name, old_value, new_value) 
	          VALUES (?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		history.TaskID, history.ChangedBy, history.FieldName,
		history.OldValue, history.NewValue,
	)
	if err != nil {
		return fmt.Errorf("failed to add task history: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	history.ID = uint64(id)
	return nil
}

func (r *taskRepository) GetHistory(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error) {
	query := `SELECT th.id, th.task_id, th.changed_by, th.field_name, th.old_value, th.new_value, th.changed_at,
	                 u.username
	          FROM task_history th
	          INNER JOIN users u ON th.changed_by = u.id
	          WHERE th.task_id = ?
	          ORDER BY th.changed_at DESC`
	rows, err := r.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task history: %w", err)
	}
	defer rows.Close()

	var history []models.TaskHistoryWithUser
	for rows.Next() {
		var h models.TaskHistoryWithUser
		err := rows.Scan(
			&h.ID, &h.TaskID, &h.ChangedBy, &h.FieldName,
			&h.OldValue, &h.NewValue, &h.ChangedAt, &h.Username,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task history: %w", err)
		}
		history = append(history, h)
	}
	return history, rows.Err()
}

func (r *taskRepository) AddComment(ctx context.Context, comment *models.TaskComment) error {
	query := `INSERT INTO task_comments (task_id, user_id, content) VALUES (?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query, comment.TaskID, comment.UserID, comment.Content)
	if err != nil {
		return fmt.Errorf("failed to add comment: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	comment.ID = uint64(id)
	return nil
}

func (r *taskRepository) GetComments(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error) {
	query := `SELECT tc.id, tc.task_id, tc.user_id, tc.content, tc.created_at, tc.updated_at,
	                 u.username
	          FROM task_comments tc
	          INNER JOIN users u ON tc.user_id = u.id
	          WHERE tc.task_id = ?
	          ORDER BY tc.created_at ASC`
	rows, err := r.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	defer rows.Close()

	var comments []models.TaskCommentWithUser
	for rows.Next() {
		var c models.TaskCommentWithUser
		err := rows.Scan(
			&c.ID, &c.TaskID, &c.UserID, &c.Content,
			&c.CreatedAt, &c.UpdatedAt, &c.Username,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}
