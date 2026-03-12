# MKK-Luna — Сервис управления задачами с командной работой

REST API сервис для управления задачами в командах с поддержкой ролевой модели, истории изменений и сложными SQL-запросами.

## Стек технологий

- **Go** (Gin Framework)
- **MySQL 8.0** — основная БД
- **Redis 7** — кеширование + rate limiting
- **Docker + Docker Compose** — контейнеризация
- **Prometheus** — метрики

## Быстрый старт

### Docker Compose (рекомендуемый)

```bash
make docker-up
```

Сервис будет доступен на `http://localhost:8080`

### Локальный запуск

1. Запустите MySQL и Redis
2. Настройте `config/config.yaml`
3. Запустите приложение:

```bash
make run
```

## Структура проекта

```
mkk-luna/
├── cmd/server/main.go          # Точка входа
├── internal/
│   ├── config/                 # Конфигурация (YAML + ENV)
│   ├── models/                 # Модели данных
│   ├── repository/             # Слой доступа к БД
│   ├── service/                # Бизнес-логика
│   ├── handler/                # HTTP хендлеры
│   ├── middleware/             # Middleware (auth, rate limit, metrics)
│   ├── cache/                  # Redis кеширование
│   └── database/               # Подключение MySQL + миграции
├── migrations/                 # SQL миграции
├── config/                     # Конфигурационные файлы
├── docker-compose.yml
├── Dockerfile
└── Makefile
```

## API Эндпоинты

### Аутентификация

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/v1/register` | Регистрация |
| POST | `/api/v1/login` | Вход (JWT) |

### Команды (требуется JWT)

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/v1/teams` | Создать команду |
| GET | `/api/v1/teams` | Список моих команд |
| POST | `/api/v1/teams/:id/invite` | Пригласить в команду |

### Задачи (требуется JWT)

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/v1/tasks` | Создать задачу |
| GET | `/api/v1/tasks` | Список задач (фильтрация + пагинация) |
| PUT | `/api/v1/tasks/:id` | Обновить задачу |
| GET | `/api/v1/tasks/:id/history` | История изменений |
| POST | `/api/v1/tasks/:id/comments` | Добавить комментарий |
| GET | `/api/v1/tasks/:id/comments` | Список комментариев |

### Аналитика (требуется JWT)

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/v1/analytics/team-stats` | Статистика команд (JOIN 3+ таблиц) |
| GET | `/api/v1/analytics/top-creators` | Топ создателей (оконная функция) |
| GET | `/api/v1/analytics/orphan-tasks` | Невалидные назначения |

### Системные

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/health` | Health check |
| GET | `/metrics` | Prometheus метрики |

## База данных

### Таблицы
- `users` — пользователи
- `teams` — команды
- `team_members` — связь пользователь↔команда (M:N) + роль
- `tasks` — задачи
- `task_history` — аудит изменений
- `task_comments` — комментарии

### Связи (10 FK)
- `teams.created_by → users.id`
- `team_members.user_id → users.id`
- `team_members.team_id → teams.id`
- `tasks.assignee_id → users.id`
- `tasks.team_id → teams.id`
- `tasks.created_by → users.id`
- `task_history.task_id → tasks.id`
- `task_history.changed_by → users.id`
- `task_comments.task_id → tasks.id`
- `task_comments.user_id → users.id`

## Сложные SQL-запросы

### а) JOIN 3+ таблиц + агрегация
Статистика команд: название, количество участников, задачи done за 7 дней.

### б) Оконная функция (ROW_NUMBER)
Топ-3 создателя задач в каждой команде за месяц.

### в) Валидация целостности (NOT EXISTS)
Задачи, где assignee не является членом команды.

## Особенности

- **Redis кеширование** — список задач команды, TTL 5 мин, инвалидация при изменениях
- **Connection pooling** — настраиваемый пул соединений MySQL
- **Rate limiting** — 100 запросов/мин на пользователя (Redis sliding window)
- **Circuit breaker** — для email сервиса приглашений
- **Graceful shutdown** — корректное завершение с таймаутом 10 сек
- **Prometheus метрики** — кол-во запросов, ошибок, время ответа
- **JWT аутентификация** — с настраиваемым временем жизни
- **Ролевая модель** — owner, admin, member в командах
- **Аудит** — история всех изменений задач

## Конфигурация

Через `config/config.yaml` + переменные окружения:

| Переменная | Описание |
|------------|----------|
| `DB_HOST` | Хост MySQL |
| `DB_PORT` | Порт MySQL |
| `DB_USER` | Пользователь MySQL |
| `DB_PASSWORD` | Пароль MySQL |
| `DB_NAME` | Имя БД |
| `REDIS_HOST` | Хост Redis |
| `REDIS_PORT` | Порт Redis |
| `JWT_SECRET` | Секрет для JWT |
| `SERVER_PORT` | Порт сервера |
| `SERVER_MODE` | Режим (debug/release) |

## Тестирование

```bash
# Unit-тесты
make test

# С покрытием
make test-coverage
```

## Примеры запросов

### Регистрация
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"username":"john","email":"john@example.com","password":"secret123"}'
```

### Вход
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

### Создание команды
```bash
curl -X POST http://localhost:8080/api/v1/teams \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Backend Team","description":"Our backend team"}'
```

### Создание задачи
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Fix bug","description":"Fix login bug","team_id":1,"priority":"high"}'
```

### Список задач с фильтрацией
```bash
curl "http://localhost:8080/api/v1/tasks?team_id=1&status=todo&page=1&page_size=10" \
  -H "Authorization: Bearer <TOKEN>"
```
