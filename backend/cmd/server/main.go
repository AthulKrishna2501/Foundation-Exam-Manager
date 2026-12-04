package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"coordinator-platform/internal/config"
	"coordinator-platform/internal/db"
	"coordinator-platform/internal/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, cfg); err != nil {
		log.Fatalf("database migrations failed: %v", err)
	}

	app := fiber.New(fiber.Config{
		ReadTimeout:           10 * time.Second,
		DisableStartupMessage: true,
	})
	routes.Register(app, pool, cfg)

	go func() {
		log.Printf("Fiber server listening on http://localhost:%s", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	log.Println("Server stopped gracefully.")
}
