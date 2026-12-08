CREATE TABLE pinned_chats (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INTEGER NOT NULL,
    chat_id BIGINT NOT NULL,

    CONSTRAINT unique_user_chat_id
        UNIQUE (user_id, chat_id),

    CONSTRAINT fk_pinned_chats_user
        FOREIGN KEY (user_id)
        REFERENCES subscriber(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_pinned_user_chats
        FOREIGN KEY (chat_id)
        REFERENCES chats(id)
        ON DELETE CASCADE
);