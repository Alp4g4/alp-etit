-- +goose Up
CREATE TABLE user_session (
    id              uuid        NOT NULL,
    user_account_id uuid        NOT NULL,
    token_hash      text        NOT NULL,
    expires_at      timestamptz NOT NULL,
    created_at      timestamptz NOT NULL,
    updated_at      timestamptz NOT NULL,

    CONSTRAINT pk_user_session PRIMARY KEY (id),
    CONSTRAINT uq_user_session_token_hash UNIQUE (token_hash),
    CONSTRAINT fk_user_session_user_account_id
        FOREIGN KEY (user_account_id) REFERENCES user_account (id) ON DELETE CASCADE
);

CREATE INDEX idx_user_session_user_account_id ON user_session (user_account_id);

-- +goose Down
DROP TABLE user_session;
