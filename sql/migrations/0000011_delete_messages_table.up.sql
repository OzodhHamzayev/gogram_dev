CREATE TABLE delete_messages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    message_id BIGINT NOT NULL,
    user_id INTEGER NOT NULL,

    deleted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_message_deletions_message
        FOREIGN KEY (message_id)
        REFERENCES messages(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_message_deletions_user
        FOREIGN KEY (user_id)
        REFERENCES subscriber(id)
        ON DELETE CASCADE,

    CONSTRAINT unique_message_user_deletion
        UNIQUE (message_id, user_id)
);