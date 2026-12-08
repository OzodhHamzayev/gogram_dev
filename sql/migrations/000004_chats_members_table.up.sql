CREATE TABLE chat_members (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INTEGER NOT NULL,

    chat_id BIGINT NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',

    joined_at timestamptz NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_chat_members_user
        FOREIGN KEY (user_id)
        REFERENCES subscriber(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_chat_members_chat
        FOREIGN KEY (chat_id)
        REFERENCES chats(id)
        ON DELETE CASCADE,

    CONSTRAINT unique_chat_member 
        UNIQUE (chat_id, user_id),
    
    CONSTRAINT check_chat_member_role 
        CHECK(role IN('user', 'admin'))

);
