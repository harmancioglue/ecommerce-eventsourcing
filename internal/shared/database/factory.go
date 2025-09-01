package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"harmancioglue/ecommerce-eventsourcing/internal/shared/config"
)

// Factory provides database connection management
type Factory struct {
	config *config.Config
	logger *zap.Logger
}

func NewFactory(cfg *config.Config, logger *zap.Logger) *Factory {
	return &Factory{
		config: cfg,
		logger: logger,
	}
}

func (f *Factory) CreatePostgreSQLPool(ctx context.Context) (*pgxpool.Pool, error) {
	// Create connection pool config
	poolConfig, err := pgxpool.ParseConfig(f.config.GetDatabaseURL())
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Configure connection pool settings
	poolConfig.MaxConns = int32(f.config.Database.MaxConnections)
	poolConfig.MinConns = int32(f.config.Database.MinConnections)
	poolConfig.MaxConnLifetime = time.Duration(f.config.Database.MaxConnLifetime) * time.Minute
	poolConfig.MaxConnIdleTime = 30 * time.Second
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = "30s"
	poolConfig.ConnConfig.RuntimeParams["lock_timeout"] = "10s"
	poolConfig.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "60s"

	f.logger.Info("Creating PostgreSQL connection pool",
		zap.String("host", f.config.Database.Host),
		zap.Int("port", f.config.Database.Port),
		zap.String("database", f.config.Database.Database),
		zap.Int("max_connections", f.config.Database.MaxConnections),
		zap.Int("min_connections", f.config.Database.MinConnections),
	)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	f.logger.Info("PostgreSQL connection pool created successfully",
		zap.Int32("max_conns", poolConfig.MaxConns),
		zap.Int32("min_conns", poolConfig.MinConns),
	)

	return pool, nil
}

func (f *Factory) HealthCheck(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("connection pool is nil")
	}

	var result int
	err := pool.QueryRow(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("health check query failed: %w", err)
	}

	if result != 1 {
		return fmt.Errorf("unexpected health check result: %d", result)
	}

	return nil
}

func (f *Factory) GetPoolStats(pool *pgxpool.Pool) *pgxpool.Stat {
	if pool == nil {
		return nil
	}
	return pool.Stat()
}

func (f *Factory) LogPoolStats(pool *pgxpool.Pool) {
	if pool == nil {
		f.logger.Warn("Cannot log pool stats: pool is nil")
		return
	}

	stats := pool.Stat()
	f.logger.Info("PostgreSQL pool statistics",
		zap.Int64("acquire_count", stats.AcquireCount()),
		zap.Int32("acquired_conns", stats.AcquiredConns()),
		zap.Int64("canceled_acquire_count", stats.CanceledAcquireCount()),
		zap.Int32("constructing_conns", stats.ConstructingConns()),
		zap.Int64("empty_acquire_count", stats.EmptyAcquireCount()),
		zap.Int32("idle_conns", stats.IdleConns()),
		zap.Int32("max_conns", stats.MaxConns()),
		zap.Int32("total_conns", stats.TotalConns()),
	)
}
