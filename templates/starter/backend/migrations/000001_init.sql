-- Migration: Initial schema
-- Your tables go here

CREATE TABLE IF NOT EXISTS items (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
