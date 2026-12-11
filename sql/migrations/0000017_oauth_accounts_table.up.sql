CREATE TABLE oauth_accounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscriber_id INTEGER NOT NULL,

    provider VARCHAR(20) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL, --sub
    email VARCHAR(255),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login_at TIMESTAMPTZ,
     
    CONSTRAINT fk_oauth_accounts_subscriber
        FOREIGN KEY (subscriber_id)
        REFERENCES subscriber(id)
        ON DELETE CASCADE,


    CONSTRAINT unique_oauth_provider_user
        UNIQUE (provider, provider_user_id),

    CONSTRAINT unique_oauth_subscriber_provider
        UNIQUE (subscriber_id, provider),

    CONSTRAINT check_oauth_provider
        CHECK (provider IN ('google'))
);