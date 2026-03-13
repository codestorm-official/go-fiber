package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

var startTime = time.Now()

func main() {
	// Load environment variables from .env if present (ignore error if file does not exist).
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	app := fiber.New(fiber.Config{
		AppName: "Go Fiber Starter",
	})

	// Middlewares
	app.Use(logger.New())
	app.Use(recover.New())

	// Routes
	registerRoutes(app)

	// Graceful shutdown support
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Printf("Fiber stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server exited")
}

func registerRoutes(app *fiber.App) {
	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to Go Fiber Starter",
		})
	})

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		uptime := time.Since(startTime).Round(time.Second).String()

		return c.JSON(fiber.Map{
			"status": "ok",
			"uptime": uptime,
		})
	})

	// Simple status/ping endpoint
	app.Get("/status", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
}

