package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/bigxxby/mkk-luna/internal/cache"
	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/repository"
)

type TaskService interface {
	CreateTask(ctx context.Context, userID uint64, req models.CreateTaskRequest) (*models.Task, error)
	GetTask(ctx context.Context, taskID uint64) (*models.Task, error)
	UpdateTask(ctx context.Context, userID uint64, taskID uint64, req models.UpdateTaskRequest) (*models.Task, error)
	ListTasks(ctx context.Context, filter models.TaskFilter) (*models.TaskListResponse, error)
	GetTaskHistory(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error)
	AddComment(ctx context.Context, userID uint64, taskID uint64, req models.CreateCommentRequest) (*models.TaskComment, error)
	GetComments(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error)
}

type taskService struct {
	taskRepo repository.TaskRepository
	teamRepo repository.TeamRepository
	cache    cache.Cache
}

func NewTaskService(taskRepo repository.TaskRepository, teamRepo repository.TeamRepository, c cache.Cache) TaskService {
	return &taskService{
		taskRepo: taskRepo,
		teamRepo: teamRepo,
		cache:    c,
	}
}

func (s *taskService) CreateTask(ctx context.Context, userID uint64, req models.CreateTaskRequest) (*models.Task, error) {
	// Проверяем, что пользователь — член команды
	isMember, err := s.teamRepo.IsMember(ctx, req.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if !isMember {
		return nil, models.ErrForbidden
	}

	// Проверяем, что assignee является членом команды
	if req.AssigneeID != nil {
		assigneeMember, err := s.teamRepo.IsMember(ctx, req.TeamID, *req.AssigneeID)
		if err != nil {
			return nil, fmt.Errorf("failed to check assignee membership: %w", err)
		}
		if !assigneeMember {
			return nil, models.ErrAssigneeNotMember
		}
	}

	task := &models.Task{
		Title:      req.Title,
		Status:     "todo",
		Priority:   "medium",
		TeamID:     req.TeamID,
		AssigneeID: req.AssigneeID,
		CreatedBy:  userID,
	}

	if req.Description != "" {
		task.Description = &req.Description
	}
	if req.Priority != "" {
		task.Priority = req.Priority
	}
	if req.DueDate != "" {
		t, err := time.Parse("2006-01-02", req.DueDate)
		if err == nil {
			task.DueDate = &t
		}
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// Инвалидируем кеш команды
	s.invalidateTeamCache(ctx, req.TeamID)

	return task, nil
}

func (s *taskService) GetTask(ctx context.Context, taskID uint64) (*models.Task, error) {
	return s.taskRepo.GetByID(ctx, taskID)
}

// historyEntry хранит данные для отложенной записи истории
type historyEntry struct {
	field  string
	oldVal string
	newVal string
}

func (s *taskService) UpdateTask(ctx context.Context, userID uint64, taskID uint64, req models.UpdateTaskRequest) (*models.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Проверяем, что пользователь — член команды
	isMember, err := s.teamRepo.IsMember(ctx, task.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if !isMember {
		return nil, models.ErrForbidden
	}

	// Собираем изменения (применяем к задаче и запоминаем для истории)
	var changes []historyEntry

	if req.Title != nil && *req.Title != task.Title {
		changes = append(changes, historyEntry{"title", task.Title, *req.Title})
		task.Title = *req.Title
	}
	if req.Description != nil {
		oldDesc := ""
		if task.Description != nil {
			oldDesc = *task.Description
		}
		if *req.Description != oldDesc {
			changes = append(changes, historyEntry{"description", oldDesc, *req.Description})
			task.Description = req.Description
		}
	}
	if req.Status != nil && *req.Status != task.Status {
		changes = append(changes, historyEntry{"status", task.Status, *req.Status})
		task.Status = *req.Status
	}
	if req.Priority != nil && *req.Priority != task.Priority {
		changes = append(changes, historyEntry{"priority", task.Priority, *req.Priority})
		task.Priority = *req.Priority
	}
	if req.AssigneeID != nil {
		oldAssignee := ""
		if task.AssigneeID != nil {
			oldAssignee = fmt.Sprintf("%d", *task.AssigneeID)
		}
		newAssignee := fmt.Sprintf("%d", *req.AssigneeID)
		if oldAssignee != newAssignee {
			// Проверяем, что новый assignee — член команды
			assigneeMember, err := s.teamRepo.IsMember(ctx, task.TeamID, *req.AssigneeID)
			if err != nil {
				return nil, fmt.Errorf("failed to check assignee membership: %w", err)
			}
			if !assigneeMember {
				return nil, models.ErrAssigneeNotMember
			}
			changes = append(changes, historyEntry{"assignee_id", oldAssignee, newAssignee})
			task.AssigneeID = req.AssigneeID
		}
	}
	if req.DueDate != nil {
		oldDue := ""
		if task.DueDate != nil {
			oldDue = task.DueDate.Format("2006-01-02")
		}
		if *req.DueDate != oldDue {
			changes = append(changes, historyEntry{"due_date", oldDue, *req.DueDate})
			if *req.DueDate != "" {
				t, err := time.Parse("2006-01-02", *req.DueDate)
				if err == nil {
					task.DueDate = &t
				}
			} else {
				task.DueDate = nil
			}
		}
	}

	// Сначала обновляем задачу в БД
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	// После успешного обновления записываем историю
	for _, ch := range changes {
		s.addHistory(ctx, taskID, userID, ch.field, ch.oldVal, ch.newVal)
	}

	// Инвалидируем кеш
	s.invalidateTeamCache(ctx, task.TeamID)

	return task, nil
}

func (s *taskService) ListTasks(ctx context.Context, filter models.TaskFilter) (*models.TaskListResponse, error) {
	filter.Validate()

	// Вспомогательные переменные для кеш-ключа
	status := ""
	if filter.Status != nil {
		status = *filter.Status
	}
	var assigneeID uint64
	if filter.AssigneeID != nil {
		assigneeID = *filter.AssigneeID
	}
	priority := ""
	if filter.Priority != nil {
		priority = *filter.Priority
	}

	// Пробуем получить из кеша
	if filter.TeamID != nil {
		cacheKey := cache.TaskListCacheKey(*filter.TeamID, status, assigneeID, priority, filter.Page, filter.PageSize)

		var cached models.TaskListResponse
		if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
			log.Println("Tasks loaded from cache")
			return &cached, nil
		}
	}

	tasks, total, err := s.taskRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = []models.Task{}
	}

	totalPages := int(total) / filter.PageSize
	if int(total)%filter.PageSize > 0 {
		totalPages++
	}

	response := &models.TaskListResponse{
		Tasks:      tasks,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}

	// Сохраняем в кеш
	if filter.TeamID != nil {
		cacheKey := cache.TaskListCacheKey(*filter.TeamID, status, assigneeID, priority, filter.Page, filter.PageSize)
		if err := s.cache.Set(ctx, cacheKey, response); err != nil {
			log.Printf("Failed to cache tasks: %v", err)
		}
	}

	return response, nil
}

func (s *taskService) GetTaskHistory(ctx context.Context, taskID uint64) ([]models.TaskHistoryWithUser, error) {
	return s.taskRepo.GetHistory(ctx, taskID)
}

func (s *taskService) AddComment(ctx context.Context, userID uint64, taskID uint64, req models.CreateCommentRequest) (*models.TaskComment, error) {
	// Проверяем существование задачи
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Проверяем, что пользователь — член команды
	isMember, err := s.teamRepo.IsMember(ctx, task.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if !isMember {
		return nil, models.ErrForbidden
	}

	comment := &models.TaskComment{
		TaskID:  taskID,
		UserID:  userID,
		Content: req.Content,
	}

	if err := s.taskRepo.AddComment(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to add comment: %w", err)
	}

	return comment, nil
}

func (s *taskService) GetComments(ctx context.Context, taskID uint64) ([]models.TaskCommentWithUser, error) {
	return s.taskRepo.GetComments(ctx, taskID)
}

func (s *taskService) addHistory(ctx context.Context, taskID, userID uint64, field, oldVal, newVal string) {
	history := &models.TaskHistory{
		TaskID:    taskID,
		ChangedBy: userID,
		FieldName: field,
		OldValue:  &oldVal,
		NewValue:  &newVal,
	}
	if err := s.taskRepo.AddHistory(ctx, history); err != nil {
		log.Printf("Failed to add task history: %v", err)
	}
}

func (s *taskService) invalidateTeamCache(ctx context.Context, teamID uint64) {
	pattern := cache.TeamTasksPattern(teamID)
	if err := s.cache.DeleteByPattern(ctx, pattern); err != nil {
		log.Printf("Failed to invalidate team cache: %v", err)
	}
}
