-- Create events table for Event Sourcing
-- This table will store all domain events as the single source of truth

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS events (
    id BIGSERIAL PRIMARY KEY,
    event_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v4(),
    aggregate_id UUID NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    event_data JSONB NOT NULL,
    event_version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT events_event_version_positive CHECK (event_version > 0)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_events_aggregate_id ON events(aggregate_id);
CREATE INDEX IF NOT EXISTS idx_events_aggregate_version ON events(aggregate_id, event_version);
CREATE INDEX IF NOT EXISTS idx_events_created_at ON events(created_at);
CREATE INDEX IF NOT EXISTS idx_events_event_type ON events(event_type);

-- Comments for documentation
COMMENT ON TABLE events IS 'Event Sourcing events table - stores all domain events as immutable facts';
COMMENT ON COLUMN events.event_id IS 'Unique identifier for each event';
COMMENT ON COLUMN events.aggregate_id IS 'Identifier of the aggregate root this event belongs to';
COMMENT ON COLUMN events.event_type IS 'Type of the domain event (e.g., ProductAddedToCart)';
COMMENT ON COLUMN events.event_data IS 'JSON data containing the event payload';
COMMENT ON COLUMN events.event_version IS 'Version number for optimistic concurrency control';
COMMENT ON COLUMN events.created_at IS 'Timestamp when the event was created';
