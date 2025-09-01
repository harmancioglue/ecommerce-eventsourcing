-- Rollback migration - remove events table and related objects

DROP INDEX IF EXISTS idx_events_event_type;
DROP INDEX IF EXISTS idx_events_created_at;  
DROP INDEX IF EXISTS idx_events_aggregate_version;
DROP INDEX IF EXISTS idx_events_aggregate_id;

DROP TABLE IF EXISTS events;
