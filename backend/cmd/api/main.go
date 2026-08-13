package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"backend/config"
	"backend/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Database & Run Migrations if DB is accessible
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Printf("Warning: Database connection failed (%v). Continuing in standalone mode...", err)
	} else {
		if err := database.RunMigrations(db); err != nil {
			log.Printf("Error running migrations: %v", err)
		} else {
			if err := database.SeedDatabase(db); err != nil {
				log.Printf("Error seeding database: %v", err)
			}
		}
	}

	// 3. Create Fiber App
	app := fiber.New(fiber.Config{
		AppName: "TUNorth-PC Building Simulator API v1.0",
	})

	// 4. Middlewares
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, HEAD, PUT, DELETE, PATCH, OPTIONS",
	}))

	// 5. Health Check Route
	api := app.Group("/api/v1")
	api.Get("/health", func(c *fiber.Ctx) error {
		dbStatus := "connected"
		if db == nil {
			dbStatus = "disconnected"
		}
		return c.JSON(fiber.Map{
			"status":   "online",
			"message":  "TUNorth-PC Building Simulator Backend API",
			"database": dbStatus,
			"version":  "1.0.0",
		})
	})

	// 6. Graceful Shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		_ = <-c
		log.Println("Gracefully shutting down backend server...")
		_ = app.Shutdown()
	}()

	// 7. Start Server
	log.Printf("Server starting on port %s...", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Printf("Server stopped: %v", err)
	}
}
