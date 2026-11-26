-- name: CreateUserSession :exec
INSERT INTO user_session (
    id, user_account_id, token_hash, expires_at, created_at, updated_at
) VALUES (
    @id, @user_account_id, @token_hash, @expires_at, @created_at, @updated_at
);

-- name: GetUserAccountBySessionTokenHash :one
SELECT ua.id, ua.email, ua.name, ua.avatar_url, ua.oauth_provider, ua.oauth_subject, ua.created_at, ua.updated_at
FROM user_session us
JOIN user_account ua ON ua.id = us.user_account_id
WHERE us.token_hash = @token_hash AND us.expires_at > @now;
