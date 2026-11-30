-- +goose Up
CREATE TABLE pending_password_resets (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    code_hash TEXT,
    reset_token_hash TEXT UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),

    CHECK (
        (code_hash IS NOT NULL AND reset_token_hash IS NULL)
        OR
        (code_hash IS NULL AND reset_token_hash IS NOT NULL)
    )
);

-- +goose Down
DROP TABLE pending_password_resets;