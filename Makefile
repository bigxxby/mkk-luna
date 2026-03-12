.PHONY: build run test test-coverage lint docker-up docker-down migrate clean

# Переменные
APP_NAME=mkk-luna
BINARY=server
MAIN_PATH=./cmd/server

# Сборка
build:
	go build -o $(BINARY) $(MAIN_PATH)

# Запуск локально
run: build
	./$(BINARY)

# Тесты
test:
	go test -v ./...

# Тесты с покрытием
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Lint
lint:
	golangci-lint run ./...

# Docker
docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f app

# Миграции (требует работающий MySQL)
migrate:
	go run $(MAIN_PATH) migrate

# Очистка
clean:
	rm -f $(BINARY)
	rm -f coverage.out coverage.html
	docker-compose down -v

# Форматирование
fmt:
	go fmt ./...

# Vet
vet:
	go vet ./...

# Полная проверка
check: fmt vet lint test
