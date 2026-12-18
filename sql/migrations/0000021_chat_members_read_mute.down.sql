DROP INDEX IF EXISTS idx_chat_members_last_read_message;

ALTER TABLE chat_members
    DROP COLUMN IF EXISTS muted_until,
    DROP COLUMN IF EXISTS last_read_message_id;
