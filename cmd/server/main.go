package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumartushar0605/caresync-go-backend/internal/config"
	"github.com/kumartushar0605/caresync-go-backend/internal/db"
	"github.com/kumartushar0605/caresync-go-backend/internal/routes"
	"github.com/kumartushar0605/caresync-go-backend/internal/services"
)

func main() {
	cfg := config.Load()

	mongoDB, err := db.Connect(cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoDB.Disconnect()

	geminiService := services.NewGeminiService(cfg.GeminiAPIKey, cfg.GeminiModel)

	router := gin.Default()
	routes.RegisterRoutes(router, mongoDB.DB, geminiService)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("CareSync Go Backend running on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited cleanly")
}
