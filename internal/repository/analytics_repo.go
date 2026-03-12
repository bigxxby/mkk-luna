package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/bigxxby/mkk-luna/internal/models"
)

type AnalyticsRepository interface {
	// а) JOIN 3+ таблиц + агрегация: статистика команд
	GetTeamStats(ctx context.Context) ([]models.TeamStats, error)
	// б) Оконная функция: топ-3 создателя задач в каждой команде за месяц
	GetTopCreators(ctx context.Context) ([]models.TopCreator, error)
	// в) Задачи, где assignee не является членом команды (валидация целостности)
	GetOrphanTasks(ctx context.Context) ([]models.OrphanTask, error)
}

type analyticsRepository struct {
	db *sql.DB
}

func NewAnalyticsRepository(db *sql.DB) AnalyticsRepository {
	return &analyticsRepository{db: db}
}

// GetTeamStats — а) Запрос с JOIN 3+ таблиц + агрегация
// "Получить для каждой команды: название, количество участников,
//
//	количество задач в статусе done за последние 7 дней"
func (r *analyticsRepository) GetTeamStats(ctx context.Context) ([]models.TeamStats, error) {
	query := `
		SELECT
			t.id AS team_id,
			t.name AS team_name,
			COUNT(DISTINCT tm.user_id) AS member_count,
			COUNT(DISTINCT CASE
				WHEN tk.status = 'done' AND tk.updated_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
				THEN tk.id
				ELSE NULL
			END) AS done_tasks_week
		FROM teams t
		LEFT JOIN team_members tm ON t.id = tm.team_id
		LEFT JOIN tasks tk ON t.id = tk.team_id
		GROUP BY t.id, t.name
		ORDER BY done_tasks_week DESC, member_count DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get team stats: %w", err)
	}
	defer rows.Close()

	var stats []models.TeamStats
	for rows.Next() {
		var s models.TeamStats
		if err := rows.Scan(&s.TeamID, &s.TeamName, &s.MemberCount, &s.DoneTasksWeek); err != nil {
			return nil, fmt.Errorf("failed to scan team stats: %w", err)
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// GetTopCreators — б) Подзапрос с оконной функцией
// "Получить топ-3 пользователя по количеству созданных задач в каждой команде за месяц"
func (r *analyticsRepository) GetTopCreators(ctx context.Context) ([]models.TopCreator, error) {
	query := `
		SELECT team_id, team_name, user_id, username, task_count, rank_in_team
		FROM (
			SELECT 
				t.id AS team_id,
				t.name AS team_name,
				u.id AS user_id,
				u.username,
				COUNT(tk.id) AS task_count,
				ROW_NUMBER() OVER (
					PARTITION BY t.id 
					ORDER BY COUNT(tk.id) DESC
				) AS rank_in_team
			FROM teams t
			INNER JOIN tasks tk ON t.id = tk.team_id 
				AND tk.created_at >= DATE_SUB(NOW(), INTERVAL 1 MONTH)
			INNER JOIN users u ON tk.created_by = u.id
			GROUP BY t.id, t.name, u.id, u.username
		) ranked
		WHERE rank_in_team <= 3
		ORDER BY team_id, rank_in_team
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get top creators: %w", err)
	}
	defer rows.Close()

	var creators []models.TopCreator
	for rows.Next() {
		var c models.TopCreator
		if err := rows.Scan(&c.TeamID, &c.TeamName, &c.UserID, &c.Username, &c.TaskCount, &c.RankInTeam); err != nil {
			return nil, fmt.Errorf("failed to scan top creator: %w", err)
		}
		creators = append(creators, c)
	}
	return creators, rows.Err()
}

// GetOrphanTasks — в) Запрос с условием по связанным таблицам
// "Найти задачи, где assignee не является членом команды этой задачи"
func (r *analyticsRepository) GetOrphanTasks(ctx context.Context) ([]models.OrphanTask, error) {
	query := `
		SELECT 
			tk.id AS task_id,
			tk.title AS task_title,
			t.id AS team_id,
			t.name AS team_name,
			u.id AS assignee_id,
			u.username AS assignee_name
		FROM tasks tk
		INNER JOIN teams t ON tk.team_id = t.id
		INNER JOIN users u ON tk.assignee_id = u.id
		WHERE tk.assignee_id IS NOT NULL
			AND NOT EXISTS (
				SELECT 1 
				FROM team_members tm 
				WHERE tm.team_id = tk.team_id 
					AND tm.user_id = tk.assignee_id
			)
		ORDER BY tk.team_id, tk.id
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get orphan tasks: %w", err)
	}
	defer rows.Close()

	var tasks []models.OrphanTask
	for rows.Next() {
		var ot models.OrphanTask
		if err := rows.Scan(&ot.TaskID, &ot.TaskTitle, &ot.TeamID, &ot.TeamName, &ot.AssigneeID, &ot.AssigneeName); err != nil {
			return nil, fmt.Errorf("failed to scan orphan task: %w", err)
		}
		tasks = append(tasks, ot)
	}
	return tasks, rows.Err()
}
