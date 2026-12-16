ALTER TABLE sessions
    ADD COLUMN last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

UPDATE sessions SET last_seen_at = created_at;
