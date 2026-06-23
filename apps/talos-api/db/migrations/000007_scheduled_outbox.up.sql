-- Add scheduled_for column for durable scheduling
ALTER TABLE outbox ADD COLUMN IF NOT EXISTS scheduled_for TIMESTAMPTZ DEFAULT NULL;

-- Partial index for efficient polling of ready events
CREATE INDEX IF NOT EXISTS idx_outbox_scheduled ON outbox(scheduled_for)
    WHERE status = 'pending' AND scheduled_for IS NOT NULL;
