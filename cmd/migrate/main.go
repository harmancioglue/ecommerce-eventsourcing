package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"go.uber.org/zap"

	"harmancioglue/ecommerce-eventsourcing/internal/shared/config"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/database"
)

func main() {
	var (
		action = flag.String("action", "up", "Migration action: up, down, status")
		steps  = flag.Int("steps", 1, "Number of steps to rollback (only for down action)")
		help   = flag.Bool("help", false, "Show help message")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Load configuration
	cfg := config.LoadConfig()
	logger.Info("Migration tool started",
		zap.String("action", *action),
		zap.String("environment", cfg.Environment),
		zap.String("database_url", maskDatabaseURL(cfg.GetDatabaseURL())),
	)

	ctx := context.Background()
	migrationManager := database.NewMigrationManager(cfg, logger)

	switch *action {
	case "up":
		if err := migrationManager.RunMigrations(ctx); err != nil {
			logger.Fatal("Failed to run migrations", zap.Error(err))
		}
		logger.Info("✅ Migrations completed successfully")

	case "down":
		if err := migrationManager.RollbackMigrations(ctx, *steps); err != nil {
			logger.Fatal("Failed to rollback migrations", zap.Error(err))
		}
		logger.Info("✅ Rollback completed successfully")

	case "status":
		if err := migrationManager.CheckMigrationStatus(ctx); err != nil {
			logger.Fatal("Failed to check migration status", zap.Error(err))
		}

	default:
		logger.Fatal("Unknown action", zap.String("action", *action))
	}
}

func showHelp() {
	fmt.Println("Database Migration Tool")
	fmt.Println("=======================")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  go run cmd/migrate/main.go [OPTIONS]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -action string")
	fmt.Println("        Migration action: up, down, status (default \"up\")")
	fmt.Println("  -steps int")
	fmt.Println("        Number of steps to rollback for 'down' action (default 1)")
	fmt.Println("  -help")
	fmt.Println("        Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/migrate/main.go -action=up")
	fmt.Println("  go run cmd/migrate/main.go -action=down -steps=2")
	fmt.Println("  go run cmd/migrate/main.go -action=status")
	fmt.Println()
	fmt.Println("Environment Variables:")
	fmt.Println("  DB_HOST           - Database host (default: localhost)")
	fmt.Println("  DB_PORT           - Database port (default: 5432)")
	fmt.Println("  DB_NAME           - Database name (default: ecommerce_eventsourcing)")
	fmt.Println("  DB_USER           - Database user (default: postgres)")
	fmt.Println("  DB_PASSWORD       - Database password (default: postgres)")
	fmt.Println("  ENVIRONMENT       - Environment (default: development)")
}

func maskDatabaseURL(url string) string {
	return "postgres://***:***@host:port/database"
}
