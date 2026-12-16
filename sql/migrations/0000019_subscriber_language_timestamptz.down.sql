ALTER TABLE subscriber
    ALTER COLUMN email_verified_at TYPE timestamp USING email_verified_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at        TYPE timestamp USING created_at        AT TIME ZONE 'UTC',
    ALTER COLUMN updated_at        TYPE timestamp USING updated_at        AT TIME ZONE 'UTC';

ALTER TABLE subscriber RENAME COLUMN language TO langauge;
