-- +goose Up
CREATE TABLE user_account (
    id             uuid        NOT NULL,
    email          text        NOT NULL,
    name           text        NOT NULL,
    avatar_url     text        NOT NULL,
    oauth_provider text        NOT NULL,
    oauth_subject  text        NOT NULL,
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL,

    CONSTRAINT pk_user_account PRIMARY KEY (id),
    CONSTRAINT uq_user_account_email UNIQUE (email),
    CONSTRAINT uq_user_account_oauth_provider_subject UNIQUE (oauth_provider, oauth_subject)
);

-- +goose Down
DROP TABLE user_account;
