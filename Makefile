# Makefile для 2025-11-19

# Установка переменных
BINARY_NAME=app
MAIN_PATH=./cmd/app
TEMPLATES_PATH=./templates
BUILD_DIR=./build

# Цель по умолчанию
.DEFAULT_GOAL := help

# === Цели ===

# Показать список команд
.PHONY: help
help:
	@echo "Доступные команды:"
	@echo "  make run          - запустить приложение"
	@echo "  make build        - собрать бинарник в ./build/"
	@echo "  make clean        - удалить бинарник"
	@echo "  make test         - запустить тесты"
	@echo "  make install      - установить бинарник в $GOBIN или $GOPATH/bin"
	@echo "  make fmt          - отформатировать код"
	@echo "  make tidy         - обновить go.mod и go.sum"
	@echo ""

# Запуск приложения
.PHONY: run
run:
	@echo "Запуск приложения..."
	@cd $(MAIN_PATH) && go run main.go

# Сборка бинарника
.PHONY: build
build: clean
	@echo "Сборка бинарника в $(BUILD_DIR)/$(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Бинарник создан: $(BUILD_DIR)/$(BINARY_NAME)"

# Установка бинарника (в $GOBIN или $GOPATH/bin)
.PHONY: install
install:
	@echo "Установка бинарника..."
	@go install $(MAIN_PATH)

# Тесты
.PHONY: test
test:
	@echo "Запуск тестов..."
	@go test -v ./...

# Форматирование
.PHONY: fmt
fmt:
	@echo "Форматирование кода..."
	@go fmt ./...

# Обновление зависимостей
.PHONY: tidy
tidy:
	@echo "Обновление go.mod и go.sum..."
	@go mod tidy

# Очистка
.PHONY: clean
clean:
	@echo "Удаление бинарника..."
	@rm -rf $(BUILD_DIR)