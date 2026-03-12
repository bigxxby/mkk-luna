package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"

	"github.com/bigxxby/mkk-luna/internal/database"
	"github.com/bigxxby/mkk-luna/internal/models"
	"github.com/bigxxby/mkk-luna/internal/repository"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	// Запускаем MySQL контейнер
	mysqlContainer, err := mysql.Run(ctx,
		"mysql:8.0",
		mysql.WithDatabase("test_mkk_luna"),
		mysql.WithUsername("root"),
		mysql.WithPassword("testpassword"),
	)
	if err != nil {
		fmt.Printf("Failed to start MySQL container: %v\n", err)
		os.Exit(1)
	}

	defer func() {
		if err := testcontainers.TerminateContainer(mysqlContainer); err != nil {
			fmt.Printf("Failed to terminate container: %v\n", err)
		}
	}()

	// Получаем connection string
	dsn, err := mysqlContainer.ConnectionString(ctx, "parseTime=true", "charset=utf8mb4", "collation=utf8mb4_unicode_ci")
	if err != nil {
		fmt.Printf("Failed to get connection string: %v\n", err)
		os.Exit(1)
	}

	// Подключаемся к MySQL
	testDB, err = sql.Open("mysql", dsn)
	if err != nil {
		fmt.Printf("Failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer testDB.Close()

	// Ждём пока MySQL будет готов
	for i := 0; i < 30; i++ {
		if err := testDB.Ping(); err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}

	// Запускаем миграции
	if err := database.RunMigrations(testDB, "../../migrations"); err != nil {
		fmt.Printf("Failed to run migrations: %v\n", err)
		os.Exit(1)
	}

	// Запускаем тесты
	code := m.Run()
	os.Exit(code)
}

func cleanupDB(t *testing.T) {
	t.Helper()
	tables := []string{"task_comments", "task_history", "tasks", "team_members", "teams", "users"}
	for _, table := range tables {
		_, err := testDB.Exec(fmt.Sprintf("DELETE FROM %s", table))
		if err != nil {
			t.Fatalf("Failed to clean table %s: %v", table, err)
		}
	}
}

func TestUserRepository_Integration(t *testing.T) {
	cleanupDB(t)
	repo := repository.NewUserRepository(testDB)
	ctx := context.Background()

	// Создаём пользователя
	user := &models.User{
		Username:     "integrationuser",
		Email:        "integration@example.com",
		PasswordHash: "$2a$10$fakehashfortest",
	}
	err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	if user.ID == 0 {
		t.Fatal("Expected non-zero user ID")
	}

	// Получаем по ID
	found, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to get user by ID: %v", err)
	}
	if found.Username != "integrationuser" {
		t.Errorf("Expected username integrationuser, got %s", found.Username)
	}

	// Получаем по email
	found, err = repo.GetByEmail(ctx, "integration@example.com")
	if err != nil {
		t.Fatalf("Failed to get user by email: %v", err)
	}
	if found.ID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, found.ID)
	}

	// Проверяем exists
	exists, err := repo.ExistsByEmail(ctx, "integration@example.com")
	if err != nil {
		t.Fatalf("Failed to check email existence: %v", err)
	}
	if !exists {
		t.Error("Expected email to exist")
	}

	exists, err = repo.ExistsByEmail(ctx, "nonexistent@example.com")
	if err != nil {
		t.Fatalf("Failed to check email existence: %v", err)
	}
	if exists {
		t.Error("Expected email not to exist")
	}
}

func TestTeamRepository_Integration(t *testing.T) {
	cleanupDB(t)
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	ctx := context.Background()

	// Создаём пользователя
	user := &models.User{
		Username:     "teamowner",
		Email:        "owner@example.com",
		PasswordHash: "$2a$10$fakehash",
	}
	if err := userRepo.Create(ctx, user); err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Создаём команду
	desc := "Integration test team"
	team := &models.Team{
		Name:        "Test Team",
		Description: &desc,
		CreatedBy:   user.ID,
	}
	if err := teamRepo.Create(ctx, team); err != nil {
		t.Fatalf("Failed to create team: %v", err)
	}
	if team.ID == 0 {
		t.Fatal("Expected non-zero team ID")
	}

	// Добавляем owner
	member := &models.TeamMember{
		TeamID: team.ID,
		UserID: user.ID,
		Role:   "owner",
	}
	if err := teamRepo.AddMember(ctx, member); err != nil {
		t.Fatalf("Failed to add member: %v", err)
	}

	// Проверяем membership
	isMember, err := teamRepo.IsMember(ctx, team.ID, user.ID)
	if err != nil {
		t.Fatalf("Failed to check membership: %v", err)
	}
	if !isMember {
		t.Error("Expected user to be a member")
	}

	// Проверяем роль
	role, err := teamRepo.GetMemberRole(ctx, team.ID, user.ID)
	if err != nil {
		t.Fatalf("Failed to get member role: %v", err)
	}
	if role != "owner" {
		t.Errorf("Expected role owner, got %s", role)
	}

	// Получаем команды пользователя
	teams, err := teamRepo.GetUserTeams(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to get user teams: %v", err)
	}
	if len(teams) != 1 {
		t.Fatalf("Expected 1 team, got %d", len(teams))
	}
	if teams[0].Name != "Test Team" {
		t.Errorf("Expected team name 'Test Team', got %s", teams[0].Name)
	}
}

func TestTaskRepository_Integration(t *testing.T) {
	cleanupDB(t)
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)
	ctx := context.Background()

	// Подготовка данных
	user := &models.User{
		Username:     "taskuser",
		Email:        "task@example.com",
		PasswordHash: "$2a$10$fakehash",
	}
	if err := userRepo.Create(ctx, user); err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	team := &models.Team{
		Name:      "Task Team",
		CreatedBy: user.ID,
	}
	if err := teamRepo.Create(ctx, team); err != nil {
		t.Fatalf("Failed to create team: %v", err)
	}

	// Создаём задачу
	task := &models.Task{
		Title:     "Test Task",
		Status:    "todo",
		Priority:  "high",
		TeamID:    team.ID,
		CreatedBy: user.ID,
	}
	if err := taskRepo.Create(ctx, task); err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}
	if task.ID == 0 {
		t.Fatal("Expected non-zero task ID")
	}

	// Получаем задачу
	found, err := taskRepo.GetByID(ctx, task.ID)
	if err != nil {
		t.Fatalf("Failed to get task: %v", err)
	}
	if found.Title != "Test Task" {
		t.Errorf("Expected title 'Test Task', got %s", found.Title)
	}
	if found.Status != "todo" {
		t.Errorf("Expected status todo, got %s", found.Status)
	}

	// Обновляем задачу
	found.Status = "in_progress"
	if err := taskRepo.Update(ctx, found); err != nil {
		t.Fatalf("Failed to update task: %v", err)
	}

	// Проверяем обновление
	updated, err := taskRepo.GetByID(ctx, task.ID)
	if err != nil {
		t.Fatalf("Failed to get updated task: %v", err)
	}
	if updated.Status != "in_progress" {
		t.Errorf("Expected status in_progress, got %s", updated.Status)
	}

	// Тестируем пагинацию
	teamID := team.ID
	filter := models.TaskFilter{
		TeamID:   &teamID,
		Page:     1,
		PageSize: 10,
	}
	tasks, total, err := taskRepo.List(ctx, filter)
	if err != nil {
		t.Fatalf("Failed to list tasks: %v", err)
	}
	if total != 1 {
		t.Errorf("Expected total 1, got %d", total)
	}
	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}

	// Добавляем историю
	oldVal := "todo"
	newVal := "in_progress"
	history := &models.TaskHistory{
		TaskID:    task.ID,
		ChangedBy: user.ID,
		FieldName: "status",
		OldValue:  &oldVal,
		NewValue:  &newVal,
	}
	if err := taskRepo.AddHistory(ctx, history); err != nil {
		t.Fatalf("Failed to add history: %v", err)
	}

	// Получаем историю
	historyList, err := taskRepo.GetHistory(ctx, task.ID)
	if err != nil {
		t.Fatalf("Failed to get history: %v", err)
	}
	if len(historyList) != 1 {
		t.Fatalf("Expected 1 history entry, got %d", len(historyList))
	}
	if historyList[0].FieldName != "status" {
		t.Errorf("Expected field_name status, got %s", historyList[0].FieldName)
	}

	// Добавляем комментарий
	comment := &models.TaskComment{
		TaskID:  task.ID,
		UserID:  user.ID,
		Content: "Test comment",
	}
	if err := taskRepo.AddComment(ctx, comment); err != nil {
		t.Fatalf("Failed to add comment: %v", err)
	}

	// Получаем комментарии
	comments, err := taskRepo.GetComments(ctx, task.ID)
	if err != nil {
		t.Fatalf("Failed to get comments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("Expected 1 comment, got %d", len(comments))
	}
	if comments[0].Content != "Test comment" {
		t.Errorf("Expected content 'Test comment', got %s", comments[0].Content)
	}
}

func TestAnalyticsRepository_Integration(t *testing.T) {
	cleanupDB(t)
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)
	analyticsRepo := repository.NewAnalyticsRepository(testDB)
	ctx := context.Background()

	// Подготовка данных
	user1 := &models.User{Username: "user1", Email: "user1@example.com", PasswordHash: "$2a$10$fake"}
	user2 := &models.User{Username: "user2", Email: "user2@example.com", PasswordHash: "$2a$10$fake"}
	if err := userRepo.Create(ctx, user1); err != nil {
		t.Fatalf("Failed to create user1: %v", err)
	}
	if err := userRepo.Create(ctx, user2); err != nil {
		t.Fatalf("Failed to create user2: %v", err)
	}

	team := &models.Team{Name: "Analytics Team", CreatedBy: user1.ID}
	if err := teamRepo.Create(ctx, team); err != nil {
		t.Fatalf("Failed to create team: %v", err)
	}

	teamRepo.AddMember(ctx, &models.TeamMember{TeamID: team.ID, UserID: user1.ID, Role: "owner"})
	teamRepo.AddMember(ctx, &models.TeamMember{TeamID: team.ID, UserID: user2.ID, Role: "member"})

	// Создаём задачи
	for i := 0; i < 3; i++ {
		taskRepo.Create(ctx, &models.Task{
			Title: fmt.Sprintf("Task %d", i), Status: "done", Priority: "medium",
			TeamID: team.ID, CreatedBy: user1.ID,
		})
	}
	taskRepo.Create(ctx, &models.Task{
		Title: "Task by user2", Status: "todo", Priority: "medium",
		TeamID: team.ID, CreatedBy: user2.ID,
	})

	// а) Тест GetTeamStats
	stats, err := analyticsRepo.GetTeamStats(ctx)
	if err != nil {
		t.Fatalf("Failed to get team stats: %v", err)
	}
	if len(stats) == 0 {
		t.Fatal("Expected at least 1 team stat")
	}
	found := false
	for _, s := range stats {
		if s.TeamID == team.ID {
			found = true
			if s.MemberCount != 2 {
				t.Errorf("Expected 2 members, got %d", s.MemberCount)
			}
			if s.DoneTasksWeek != 3 {
				t.Errorf("Expected 3 done tasks, got %d", s.DoneTasksWeek)
			}
		}
	}
	if !found {
		t.Error("Expected to find team in stats")
	}

	// б) Тест GetTopCreators
	creators, err := analyticsRepo.GetTopCreators(ctx)
	if err != nil {
		t.Fatalf("Failed to get top creators: %v", err)
	}
	if len(creators) < 1 {
		t.Fatal("Expected at least 1 creator")
	}

	// в) Тест GetOrphanTasks — создаём задачу с assignee не из команды
	user3 := &models.User{Username: "outsider", Email: "outsider@example.com", PasswordHash: "$2a$10$fake"}
	if err := userRepo.Create(ctx, user3); err != nil {
		t.Fatalf("Failed to create user3: %v", err)
	}
	taskRepo.Create(ctx, &models.Task{
		Title: "Orphan Task", Status: "todo", Priority: "medium",
		TeamID: team.ID, AssigneeID: &user3.ID, CreatedBy: user1.ID,
	})

	orphans, err := analyticsRepo.GetOrphanTasks(ctx)
	if err != nil {
		t.Fatalf("Failed to get orphan tasks: %v", err)
	}
	if len(orphans) != 1 {
		t.Fatalf("Expected 1 orphan task, got %d", len(orphans))
	}
	if orphans[0].AssigneeName != "outsider" {
		t.Errorf("Expected assignee name 'outsider', got %s", orphans[0].AssigneeName)
	}
}
