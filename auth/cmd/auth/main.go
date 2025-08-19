package main

import (
	"auth/internal/handlers"
	"auth/internal/storage"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Crear storage
	store := storage.NewMemoryStorage()
	
	// Crear handlers
	registerHandler := handlers.NewRegisterHandler(store)
	
	// Configurar rutas
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handlers.HealthHandler)
	mux.Handle("/v1/users/register", registerHandler)
	
	// Configurar servidor
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	// Canal para recibir señales de sistema
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	
	// Iniciar servidor en goroutine
	go func() {
		log.Printf("Servidor iniciado en puerto :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error al iniciar servidor: %v", err)
		}
	}()
	
	// Esperar señal de cierre
	<-quit
	log.Println("Cerrando servidor...")
	
	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Error al cerrar servidor: %v", err)
	}
	
	log.Println("Servidor cerrado correctamente")
}