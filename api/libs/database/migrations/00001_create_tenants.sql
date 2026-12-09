-- +goose Up
CREATE SCHEMA IF NOT EXISTS iam;

CREATE TABLE
    iam.tenants (
        id       UUID PRIMARY KEY,
        name     TEXT NOT NULL,
        slug     TEXT NOT NULL UNIQUE,
        language TEXT NOT NULL,
        timezone TEXT NOT NULL
    );

COMMENT ON COLUMN iam.tenants.timezone IS 'IANA timezone in which the tenant''s delivery hours and weekdays are read.';

-- +goose Down
DROP TABLE IF EXISTS iam.tenants;

DROP SCHEMA IF EXISTS iam;
