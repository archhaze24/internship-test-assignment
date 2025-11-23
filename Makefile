.PHONY: build run test clean docker-up docker-down docker-clean migrate-up migrate-down dev dev-stop

# Переменные
BINARY_NAME=server
MAIN_PATH=./cmd/server
MIGRATIONS_PATH=./migrations

# Сборка проекта
build:
	go build -o $(BINARY_NAME) $(MAIN_PATH)

# Запуск проекта локально
run:
	go run $(MAIN_PATH)

# Запуск тестов
test:
	go test -v ./...

# Очистка
clean:
	go clean
	rm -f $(BINARY_NAME)

# Запуск через docker-compose
docker-up:
	docker-compose up -d

# Остановка docker-compose
docker-down:
	docker-compose down

# Полная очистка docker-compose (включая тома)
docker-clean:
	docker-compose down -v

# Применение миграций
migrate-up:
	docker-compose run --rm migrate

# Откат миграций (через Docker)
migrate-down:
	docker run --rm -v $(shell pwd)/$(MIGRATIONS_PATH):/migrations --network host migrate/migrate:latest \
		-path /migrations \
		-database "postgres://postgres:postgres@localhost:5432/pr_reviewer_db?sslmode=disable" \
		down

# Установка зависимостей
deps:
	go mod download
	go mod tidy

# Форматирование кода
fmt:
	go fmt ./...

# Генерация go.sum
tidy:
	go mod tidy

# Запуск в dev режиме (только PostgreSQL + локальный сервер)
dev:
	docker-compose up -d postgres
	make migrate-up
	make run

# Остановка dev окружения
dev-stop:
	docker-compose stop postgres

