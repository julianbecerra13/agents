package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	httpHandlers "users-service/internal/http"
	"users-service/internal/store"
)

func main() {
	// Configurar logger estructurado
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Leer configuración de variables de entorno
	config := loadConfig(logger)
	
	// Crear store en memoria
	userStore := store.NewMemoryStore()
	
	// Crear servidor con dependencias
	server := httpHandlers.NewServer(userStore, logger, config.BcryptCost)
	
	// Configurar rutas
	mux := setupRoutes(server, logger)
	
	// Configurar servidor HTTP
	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", config.Port),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}

	// Canal para manejar señales del sistema
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	// Iniciar servidor en goroutine
	go func() {
		logger.Info("Starting server",
			"port", config.Port,
			"bcrypt_cost", config.BcryptCost,
		)
		
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("Server started successfully",
		"port", config.Port,
		"healthz", fmt.Sprintf("http://localhost:%d/healthz", config.Port),
		"register", fmt.Sprintf("http://localhost:%d/v1/users/register", config.Port),
	)

	// Esperar señal de shutdown
	<-signalChan
	logger.Info("Received shutdown signal, gracefully shutting down...")

	// Graceful shutdown con timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("Server shutdown completed")
}

// Config contiene la configuración del servidor
type Config struct {
	Port       int
	BcryptCost int
}

// loadConfig carga la configuración desde variables de entorno
func loadConfig(logger *slog.Logger) Config {
	config := Config{
		Port:       8080, // default
		BcryptCost: 12,   // default bcrypt cost
	}

	// Leer PORT
	if portStr := os.Getenv("PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 && port <= 65535 {
			config.Port = port
		} else {
			logger.Warn("Invalid PORT value, using default", "port", portStr, "default", config.Port)
		}
	}

	// Leer BCRYPT_COST
	if costStr := os.Getenv("BCRYPT_COST"); costStr != "" {
		if cost, err := strconv.Atoi(costStr); err == nil && cost >= 4 && cost <= 31 {
			config.BcryptCost = cost
		} else {
			logger.Warn("Invalid BCRYPT_COST value, using default", "cost", costStr, "default", config.BcryptCost)
		}
	}

	return config
}

// setupRoutes configura las rutas del servidor con middleware
func setupRoutes(server *httpHandlers.Server, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	// Registrar rutas
	mux.HandleFunc("/healthz", server.HealthzHandler)
	mux.HandleFunc("/v1/users/register", server.RegisterHandler)
	mux.HandleFunc("/v1/users/stats", server.GetUsersHandler) // Para debug/testing

	// Aplicar middleware en orden
	var handler http.Handler = mux
	
	// Security headers
	handler = httpHandlers.SecurityMiddleware()(handler)
	
	// CORS
	handler = httpHandlers.CORSMiddleware()(handler)
	
	// Timeout
	handler = httpHandlers.TimeoutMiddleware(30*time.Second)(handler)
	
	// Recovery (debe estar antes del logging para capturar panics)
	handler = httpHandlers.RecoveryMiddleware(logger)(handler)
	
	// Logging (debe ser el último middleware para loguear todo)
	handler = httpHandlers.LoggingMiddleware(logger)(handler)

	return handler
}