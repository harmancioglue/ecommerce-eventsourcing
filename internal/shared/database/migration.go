package database

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"harmancioglue/ecommerce-eventsourcing/internal/shared/config"
)

// MigrationManager handles database migrations
type MigrationManager struct {
	config *config.Config
	logger *zap.Logger
}

// NewMigrationManager creates a new migration manager
func NewMigrationManager(cfg *config.Config, logger *zap.Logger) *MigrationManager {
	return &MigrationManager{
		config: cfg,
		logger: logger,
	}
}

// RunMigrations executes database migrations
func (mm *MigrationManager) RunMigrations(ctx context.Context) error {
	migrationPath, err := filepath.Abs("migrations")
	if err != nil {
		return fmt.Errorf("failed to get migrations path: %w", err)
	}

	sourceURL := fmt.Sprintf("file://%s", migrationPath)
	databaseURL := mm.config.GetDatabaseURL()

	mm.logger.Info("Running database migrations",
		zap.String("source", sourceURL),
		zap.String("database_url", maskPassword(databaseURL)),
	)

	m, err := migrate.New(sourceURL, databaseURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer func() {
		if sourceErr, dbErr := m.Close(); sourceErr != nil || dbErr != nil {
			mm.logger.Error("Error closing migrate instance",
				zap.Error(sourceErr),
				zap.Error(dbErr),
			)
		}
	}()

	// Run migrations
	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			mm.logger.Info("No migrations to run - database is up to date")
			return nil
		}
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	mm.logger.Info("Database migrations completed successfully")
	return nil
}

// RollbackMigrations rolls back database migrations
func (mm *MigrationManager) RollbackMigrations(ctx context.Context, steps int) error {
	migrationPath, err := filepath.Abs("migrations")
	if err != nil {
		return fmt.Errorf("failed to get migrations path: %w", err)
	}

	sourceURL := fmt.Sprintf("file://%s", migrationPath)
	databaseURL := mm.config.GetDatabaseURL()

	mm.logger.Info("Rolling back database migrations",
		zap.Int("steps", steps),
		zap.String("source", sourceURL),
	)

	m, err := migrate.New(sourceURL, databaseURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	if err := m.Steps(-steps); err != nil {
		return fmt.Errorf("failed to rollback migrations: %w", err)
	}

	mm.logger.Info("Database rollback completed successfully")
	return nil
}

// CheckMigrationStatus checks the current migration status
func (mm *MigrationManager) CheckMigrationStatus(ctx context.Context) error {
	migrationPath, err := filepath.Abs("migrations")
	if err != nil {
		return fmt.Errorf("failed to get migrations path: %w", err)
	}

	sourceURL := fmt.Sprintf("file://%s", migrationPath)
	databaseURL := mm.config.GetDatabaseURL()

	m, err := migrate.New(sourceURL, databaseURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil {
		if err == migrate.ErrNilVersion {
			mm.logger.Info("No migrations have been applied yet")
			return nil
		}
		return fmt.Errorf("failed to get migration version: %w", err)
	}

	mm.logger.Info("Migration status",
		zap.Uint("current_version", version),
		zap.Bool("dirty", dirty),
	)

	if dirty {
		mm.logger.Warn("Database is in dirty state - manual intervention may be required")
	}

	return nil
}

// WaitForDatabase waits for the database to become available
func (mm *MigrationManager) WaitForDatabase(ctx context.Context, pool *pgxpool.Pool, maxRetries int) error {
	for i := 0; i < maxRetries; i++ {
		if err := pool.Ping(ctx); err == nil {
			mm.logger.Info("Database is available")
			return nil
		}

		mm.logger.Info("Waiting for database to become available",
			zap.Int("attempt", i+1),
			zap.Int("max_retries", maxRetries),
		)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
			// Wait 2 seconds between retries
		}
	}

	return fmt.Errorf("database not available after %d retries", maxRetries)
}

func maskPassword(databaseURL string) string {
	// Simple password masking for security
	// This is a basic implementation - in production, use a more robust solution
	return "postgres://***:***@host:port/database"
}
