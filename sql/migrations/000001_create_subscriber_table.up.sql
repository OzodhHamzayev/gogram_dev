CREATE TABLE subscriber (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_name         VARCHAR(255) UNIQUE,
    email             VARCHAR(255) UNIQUE,
    email_verified_at timestamp,
    name              VARCHAR(255),
    bio               VARCHAR,
    langauge          VARCHAR(10),
    avatar_url        VARCHAR,
    created_at        timestamp DEFAULT CURRENT_TIMESTAMP,
    updated_at        timestamp DEFAULT CURRENT_TIMESTAMP
);
