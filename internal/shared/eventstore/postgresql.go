package eventstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
)

// PostgreSQLEventStore implements EventStore interface using PostgreSQL
type PostgreSQLEventStore struct {
	pool *pgxpool.Pool
}

// NewPostgreSQLEventStore creates a new PostgreSQL-backed event store
func NewPostgreSQLEventStore(pool *pgxpool.Pool) *PostgreSQLEventStore {
	return &PostgreSQLEventStore{
		pool: pool,
	}
}

// SaveEvent saves an event to the PostgreSQL database
func (es *PostgreSQLEventStore) SaveEvent(ctx context.Context, event domain.Event) error {
	// Start a transaction for consistency
	tx, err := es.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Serialize event data to JSON
	eventData, err := json.Marshal(event.GetData())
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	// Insert event into database
	query := `
		INSERT INTO events (event_id, aggregate_id, event_type, event_data, event_version, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err = tx.Exec(ctx, query,
		event.GetEventID(),
		event.GetAggregateID(),
		event.GetEventType(),
		eventData,
		event.GetVersion(),
		event.GetTimestamp(),
	)

	if err != nil {
		return fmt.Errorf("failed to insert event: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetEventsByAggregate retrieves all events for a specific aggregate ID
func (es *PostgreSQLEventStore) GetEventsByAggregate(ctx context.Context, aggregateID domain.AggregateID) ([]domain.Event, error) {
	query := `
		SELECT event_id, aggregate_id, event_type, event_data, event_version, created_at
		FROM events 
		WHERE aggregate_id = $1 
		ORDER BY event_version ASC, created_at ASC
	`

	rows, err := es.pool.Query(ctx, query, aggregateID)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var (
			eventID   domain.EventID
			aggID     domain.AggregateID
			eventType domain.EventType
			eventData []byte
			version   int
			createdAt time.Time
		)

		err := rows.Scan(&eventID, &aggID, &eventType, &eventData, &version, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event row: %w", err)
		}

		// Create base event
		event := &domain.BaseEvent{
			EventID:     eventID,
			AggregateID: aggID,
			EventType:   eventType,
			Data:        eventData,
			Timestamp:   createdAt,
			Version:     version,
		}

		events = append(events, event)
	}

	// Check for errors after iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return events, nil
}

// GetEventsByAggregateFromVersion retrieves events for an aggregate starting from a specific version
func (es *PostgreSQLEventStore) GetEventsByAggregateFromVersion(ctx context.Context, aggregateID domain.AggregateID, fromVersion int) ([]domain.Event, error) {
	query := `
		SELECT event_id, aggregate_id, event_type, event_data, event_version, created_at
		FROM events 
		WHERE aggregate_id = $1 AND event_version >= $2
		ORDER BY event_version ASC, created_at ASC
	`

	rows, err := es.pool.Query(ctx, query, aggregateID, fromVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to query events from version: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var (
			eventID   domain.EventID
			aggID     domain.AggregateID
			eventType domain.EventType
			eventData []byte
			version   int
			createdAt time.Time
		)

		err := rows.Scan(&eventID, &aggID, &eventType, &eventData, &version, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event row: %w", err)
		}

		event := &domain.BaseEvent{
			EventID:     eventID,
			AggregateID: aggID,
			EventType:   eventType,
			Data:        eventData,
			Timestamp:   createdAt,
			Version:     version,
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return events, nil
}

// GetEventsByDateRange retrieves events within a specific date range
func (es *PostgreSQLEventStore) GetEventsByDateRange(ctx context.Context, from, to time.Time) ([]domain.Event, error) {
	query := `
		SELECT event_id, aggregate_id, event_type, event_data, event_version, created_at
		FROM events 
		WHERE created_at >= $1 AND created_at <= $2
		ORDER BY created_at ASC
	`

	rows, err := es.pool.Query(ctx, query, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query events by date range: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var (
			eventID   domain.EventID
			aggID     domain.AggregateID
			eventType domain.EventType
			eventData []byte
			version   int
			createdAt time.Time
		)

		err := rows.Scan(&eventID, &aggID, &eventType, &eventData, &version, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event row: %w", err)
		}

		event := &domain.BaseEvent{
			EventID:     eventID,
			AggregateID: aggID,
			EventType:   eventType,
			Data:        eventData,
			Timestamp:   createdAt,
			Version:     version,
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return events, nil
}

// GetEventsByType retrieves all events of a specific type
func (es *PostgreSQLEventStore) GetEventsByType(ctx context.Context, eventType domain.EventType) ([]domain.Event, error) {
	query := `
		SELECT event_id, aggregate_id, event_type, event_data, event_version, created_at
		FROM events 
		WHERE event_type = $1
		ORDER BY created_at ASC
	`

	rows, err := es.pool.Query(ctx, query, eventType)
	if err != nil {
		return nil, fmt.Errorf("failed to query events by type: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var (
			eventID   domain.EventID
			aggID     domain.AggregateID
			eType     domain.EventType
			eventData []byte
			version   int
			createdAt time.Time
		)

		err := rows.Scan(&eventID, &aggID, &eType, &eventData, &version, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event row: %w", err)
		}

		event := &domain.BaseEvent{
			EventID:     eventID,
			AggregateID: aggID,
			EventType:   eType,
			Data:        eventData,
			Timestamp:   createdAt,
			Version:     version,
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return events, nil
}

// GetEventCount returns the total number of events in the store
func (es *PostgreSQLEventStore) GetEventCount(ctx context.Context) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM events`

	err := es.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get event count: %w", err)
	}

	return count, nil
}

// GetEventCountByType returns the count of events by type
func (es *PostgreSQLEventStore) GetEventCountByType(ctx context.Context, eventType domain.EventType) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM events WHERE event_type = $1`

	err := es.pool.QueryRow(ctx, query, eventType).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get event count by type: %w", err)
	}

	return count, nil
}

// GetEventCountByAggregate returns the count of events for a specific aggregate
func (es *PostgreSQLEventStore) GetEventCountByAggregate(ctx context.Context, aggregateID domain.AggregateID) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM events WHERE aggregate_id = $1`

	err := es.pool.QueryRow(ctx, query, aggregateID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get event count by aggregate: %w", err)
	}

	return count, nil
}

// HealthCheck performs a health check on the PostgreSQL connection
func (es *PostgreSQLEventStore) HealthCheck(ctx context.Context) error {
	return es.pool.Ping(ctx)
}

// Close closes the database connection pool
func (es *PostgreSQLEventStore) Close() {
	es.pool.Close()
}
