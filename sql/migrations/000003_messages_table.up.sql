CREATE TABLE messages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    client_id_uuid UUID NOT NULL,
    chat_id BIGINT NOT NULL,
    sender_id INTEGER NOT NULL,
    reply_to_id BIGINT,

    body TEXT NOT NULL,

    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz,
    deleted_at timestamptz,

    CONSTRAINT fk_messages_chat 
        FOREIGN KEY (chat_id)
        REFERENCES chats(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_messages_sender
        FOREIGN KEY (sender_id)
        REFERENCES subscriber(id),

    CONSTRAINT fk_messages_sender_reply 
        FOREIGN KEY (reply_to_id)
        REFERENCES messages(id)
        ON DELETE SET NULL,


    CONSTRAINT unique_messages_client_id
        UNIQUE (sender_id, client_id_uuid)
);

CREATE INDEX idx_messages_chat_created
ON messages(chat_id, created_at DESC);