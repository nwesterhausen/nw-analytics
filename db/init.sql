-- db/init.sql
-- This script creates the tables for the analytics pipeline with the new data model.

-- Create a table to store the defined event types for data consistency.
CREATE TABLE IF NOT EXISTS event_types (
    event_name VARCHAR(255) PRIMARY KEY,
    description TEXT
);

-- Populate the event_types table with the allowed events.
-- The ON CONFLICT DO NOTHING ensures this is safe to run multiple times.
INSERT INTO event_types (event_name, description) VALUES
    ('clientDetail', 'Details about the client application.'),
    ('worldCreate', 'A new world was created.'),
    ('blueprintCreate', 'A new blueprint was created.'),
    ('spellCreate', 'A new spell was created.'),
    ('itemCreate', 'A new item was created.'),
    ('achievement', 'A user earned an achievement.'),
    ('worldLoad', 'A world was loaded.'),
    ('worldEnter', 'A user entered a world.'),
    ('worldExit', 'A user exited a world.'),
    ('worldSave', 'A world was saved.'),
    ('worldDelete', 'A world was deleted.'),
    ('combatStarted', 'A combat encounter started.'),
    ('combatEnded', 'A combat encounter ended.'),
    ('levelUp', 'A user leveled up.'),
    ('travelToWorld', 'A user traveled to a different world.'),
    ('generationError', 'An error occurred during world/item generation.'),
    ('clientError', 'An error occurred on the client.'),
    ('genericError', 'A generic, un-categorized error occurred.'),
    ('serverDetail', 'Details about the server application.'),
    ('serverError', 'An error occurred on the server.'),
    ('serverRestart', 'The server was restarted.'),
    ('serverShutdown', 'The server was shut down.'),
    ('serverStart', 'The server was started.')
ON CONFLICT (event_name) DO NOTHING;


-- Create the main events table.
CREATE TABLE IF NOT EXISTS events (
    -- The primary key is a ULID (26 characters) provided by the client.
    id VARCHAR(26) PRIMARY KEY,

    -- The name of the event, constrained by the event_types table.
    event_identifier VARCHAR(255) NOT NULL,

    -- An identifier for the source of the event (the client or server id).
    source_identifier VARCHAR(26) NOT NULL,

    -- The specific JSON data payload for this event.
    data JSONB,

    -- A timestamp that defaults to when the record was created.
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Foreign key constraint to ensure event_identifier is valid.
    CONSTRAINT fk_event_identifier
        FOREIGN KEY(event_identifier)
        REFERENCES event_types(event_name)
);

-- Add an index to the created_at column for faster time-based queries.
CREATE INDEX IF NOT EXISTS idx_events_created_at ON events(created_at);

-- Add an index on the event identifier for quick filtering by event type.
CREATE INDEX IF NOT EXISTS idx_events_event_identifier ON events(event_identifier);

-- Add an index on the source identifier.
CREATE INDEX IF NOT EXISTS idx_events_source_identifier ON events(source_identifier);
