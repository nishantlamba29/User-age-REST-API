package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	// Import the MySQL driver.
	// The underscore "_" means we import it for its side effects only.
	// The driver registers itself with database/sql when imported.
	_ "github.com/go-sql-driver/mysql"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"user-age-api/config"
	"user-age-api/db/sqlc"
	"user-age-api/internal/handler"
	"user-age-api/internal/logger"
	"user-age-api/internal/middleware"
	"user-age-api/internal/repository"
	"user-age-api/internal/routes"
	"user-age-api/internal/service"
)

// main is the entry point of our application.
// It wires everything together and starts the server.
//
// The flow is:
//  1. Load configuration (from environment variables)
//  2. Initialize the logger (Uber Zap)
//  3. Connect to the database (MySQL)
//  4. Create the layers: SQLC Queries → Repository → Service → Handler
//  5. Set up routes and middleware
//  6. Start the Fiber server
func main() {
	// -----------------------------------------------------------------------
	// Step 1: Load Configuration
	// -----------------------------------------------------------------------
	cfg := config.Load()

	// -----------------------------------------------------------------------
	// Step 2: Initialize Logger
	// -----------------------------------------------------------------------
	zapLogger := logger.New()
	// defer ensures Sync() is called when main() exits.
	// Sync flushes any buffered log entries — important so no logs are lost.
	defer zapLogger.Sync()

	zapLogger.Info("starting application")

	// -----------------------------------------------------------------------
	// Step 3: Connect to MySQL Database
	// -----------------------------------------------------------------------
	// DSN (Data Source Name) is the connection string for MySQL.
	// Format: username:password@tcp(host:port)/database?options
	// parseTime=true tells the driver to automatically parse DATE/DATETIME into time.Time
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	// sql.Open creates a connection pool (it doesn't actually connect yet).
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		zapLogger.Fatal("failed to open database", zap.Error(err))
	}
	defer db.Close()

	// db.Ping actually tries to connect to the database.
	// This verifies our connection settings are correct.
	if err := db.Ping(); err != nil {
		zapLogger.Fatal("failed to connect to database", zap.Error(err))
	}

	zapLogger.Info("connected to database successfully")

	// -----------------------------------------------------------------------
	// Step 4: Wire Up the Layers
	// -----------------------------------------------------------------------
	// This is called "dependency injection" — we pass dependencies into each layer.
	// Each layer only knows about the layer below it.
	//
	// Database → SQLC Queries → Repository → Service → Handler
	//
	queries := sqlc.New(db)                                  // SQLC generated queries
	userRepo := repository.NewUserRepository(queries)         // Repository wraps SQLC
	userService := service.NewUserService(userRepo, zapLogger) // Service uses repository
	userHandler := handler.NewUserHandler(userService, zapLogger) // Handler uses service

	// -----------------------------------------------------------------------
	// Step 5: Set Up Fiber App with Middleware and Routes
	// -----------------------------------------------------------------------
	app := fiber.New(fiber.Config{
		// AppName is displayed in Fiber's startup message.
		AppName: "User Age API v1.0.0",
	})

	// Register the request logging middleware.
	// This runs for EVERY request before it reaches the route handler.
	app.Use(middleware.RequestLogger(zapLogger))

	// Register all the API routes.
	routes.Setup(app, userHandler)

	// -----------------------------------------------------------------------
	// Step 6: Graceful Shutdown
	// -----------------------------------------------------------------------
	// Listen for OS signals (Ctrl+C or system shutdown) to stop the server cleanly.
	// This ensures in-flight requests are completed before shutting down.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start the server in a goroutine (runs in the background).
	go func() {
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	zapLogger.Info("server started", zap.String("port", cfg.AppPort))

	// Block here until we receive a shutdown signal.
	<-quit
	zapLogger.Info("shutting down server...")

	// Shutdown the Fiber server gracefully.
	if err := app.Shutdown(); err != nil {
		zapLogger.Error("error during shutdown", zap.Error(err))
	}

	zapLogger.Info("server stopped")
}
