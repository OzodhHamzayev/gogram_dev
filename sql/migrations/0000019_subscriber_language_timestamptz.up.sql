ALTER TABLE subscriber RENAME COLUMN langauge TO language;

ALTER TABLE subscriber
    ALTER COLUMN email_verified_at TYPE timestamptz USING email_verified_at AT TIME ZONE 'UTC',
    ALTER COLUMN created_at        TYPE timestamptz USING created_at        AT TIME ZONE 'UTC',
    ALTER COLUMN updated_at        TYPE timestamptz USING updated_at        AT TIME ZONE 'UTC';
