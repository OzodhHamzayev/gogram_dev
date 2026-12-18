ALTER TABLE chat_members
    ADD COLUMN last_read_message_id BIGINT
        CONSTRAINT fk_chat_members_last_read_message
        REFERENCES messages(id) ON DELETE SET NULL,

    ADD COLUMN muted_until TIMESTAMPTZ;

CREATE INDEX idx_chat_members_last_read_message
    ON chat_members (last_read_message_id)
    WHERE last_read_message_id IS NOT NULL;
