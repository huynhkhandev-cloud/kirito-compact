-- name: CreateAccount :exec
INSERT INTO accounts (id, username, password_hash)
VALUES ($1, $2, $3);

-- name: GetAccountByUsername :one
SELECT id, username, password_hash
FROM accounts
WHERE lower(username) = lower(sqlc.arg(username)::text);
