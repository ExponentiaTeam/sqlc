-- name: GetUser :one
SELECT id, username, email, created_at, is_active
FROM users
WHERE id = @id;

-- name: GetUserByUsername :one
SELECT id, username, email, created_at, is_active
FROM users
WHERE username = @username;

-- name: ListUsers :many
SELECT id, username, email, created_at, is_active
FROM users
WHERE is_active = @is_active
ORDER BY created_at DESC;

-- name: ListAllUsers :many
SELECT id, username, email, created_at, is_active
FROM users
ORDER BY username;

-- name: CreateUser :exec
INSERT INTO users (id, username, email, created_at, is_active)
VALUES (@id, @username, @email, @created_at, @is_active);

-- name: UpdateUser :exec
UPDATE users
SET email = @email, is_active = @is_active
WHERE id = @id;

-- name: UpdateUsername :exec
UPDATE users
SET username = @username
WHERE id = @id;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = @id;

-- name: DeleteInactiveUsers :exec
DELETE FROM users
WHERE is_active = FALSE;

-- name: CountUsers :one
SELECT COUNT(*) as count
FROM users;

-- name: CountActiveUsers :one
SELECT COUNT(*) as count
FROM users
WHERE is_active = TRUE;
