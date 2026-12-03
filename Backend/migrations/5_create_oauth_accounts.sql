-- +goose Up
ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;

CREATE UNIQUE INDEX users_email_lower_unique ON users (lower(email));

CREATE TABLE auth_identities (
    provider TEXT NOT NULL,
    provider_user_id TEXT NOT NULL,
    user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (provider, provider_user_id)
);

CREATE TABLE pending_oauth_signups (
    token_hash TEXT PRIMARY KEY,
    provider TEXT NOT NULL,
    provider_user_id TEXT NOT NULL,
    email VARCHAR(100) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    UNIQUE (provider, provider_user_id)
);

-- +goose Down
ALTER TABLE users ALTER COLUMN password_hash SET NOT NULL;
DROP TABLE pending_oauth_signups;
DROP TABLE auth_identities;
DROP INDEX users_email_lower_unique;