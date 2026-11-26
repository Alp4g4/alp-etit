-- name: CreateUserAccount :exec
INSERT INTO user_account (
    id, email, name, avatar_url, oauth_provider, oauth_subject, created_at, updated_at
) VALUES (
    @id, @email, @name, @avatar_url, @oauth_provider, @oauth_subject, @created_at, @updated_at
);

-- name: GetUserAccountByOAuthIdentity :one
SELECT id, email, name, avatar_url, oauth_provider, oauth_subject, created_at, updated_at
FROM user_account
WHERE oauth_provider = @oauth_provider AND oauth_subject = @oauth_subject;

-- name: UpdateUserAccount :execrows
UPDATE user_account
SET email = @email,
    name = @name,
    avatar_url = @avatar_url,
    oauth_provider = @oauth_provider,
    oauth_subject = @oauth_subject,
    updated_at = @updated_at
WHERE id = @id;
