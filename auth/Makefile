.PHONY: build test run clean deps

# Variables
APP_NAME=auth
BINARY_PATH=bin/$(APP_NAME)
MAIN_PATH=cmd/auth/main.go

# Compilar la aplicación
build:
	@echo "Compilando $(APP_NAME)..."
	@mkdir -p bin
	go build -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "Compilación completada: $(BINARY_PATH)"

# Ejecutar tests
test:
	@echo "Ejecutando tests..."
	go test -v ./...

# Ejecutar tests con cobertura
test-coverage:
	@echo "Ejecutando tests con cobertura..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Reporte de cobertura generado: coverage.html"

# Ejecutar la aplicación
run:
	@echo "Ejecutando $(APP_NAME)..."
	go run $(MAIN_PATH)

# Ejecutar con go run en desarrollo
dev:
	@echo "Ejecutando en modo desarrollo..."
	go run $(MAIN_PATH)

# Instalar dependencias
deps:
	@echo "Instalando dependencias..."
	go mod tidy
	go mod download

# Limpiar archivos generados
clean:
	@echo "Limpiando archivos generados..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Verificar formato del código
fmt:
	@echo "Verificando formato del código..."
	go fmt ./...

# Ejecutar linter
lint:
	@echo "Ejecutando linter..."
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint no está instalado"; exit 1; }
	golangci-lint run

# Verificar todo (tests, formato, linter)
check: fmt test
	@echo "Verificaciones completadas"

# Mostrar ayuda
help:
	@echo "Comandos disponibles:"
	@echo "  build         - Compilar la aplicación"
	@echo "  test          - Ejecutar tests"
	@echo "  test-coverage - Ejecutar tests con cobertura"
	@echo "  run           - Ejecutar la aplicación compilada"
	@echo "  dev           - Ejecutar en modo desarrollo"
	@echo "  deps          - Instalar dependencias"
	@echo "  clean         - Limpiar archivos generados"
	@echo "  fmt           - Verificar formato del código"
	@echo "  lint          - Ejecutar linter"
	@echo "  check         - Ejecutar formato y tests"
	@echo "  help          - Mostrar esta ayuda"