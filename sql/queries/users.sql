-- name: CreateUser :one
INSERT INTO
  users (id, created_at, updated_at, email, hashed_password)
VALUES
    (gen_random_uuid(), now(), now(), $1, $2)
RETURNING *;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1;

-- name: GetUserByRefreshToken :one
SELECT *
FROM users
INNER JOIN refresh_tokens
ON users.id = refresh_tokens.user_id
WHERE refresh_tokens.token = $1;

-- name: UpdateUserCredentials :one
UPDATE users
SET 
email = $1,
hashed_password = $2,
updated_at = now()
WHERE id = $3
RETURNING *;

-- name: UpgradeUserAccount :one
UPDATE users
SET
is_chirpy_red = true
WHERE id = $1
RETURNING *;

