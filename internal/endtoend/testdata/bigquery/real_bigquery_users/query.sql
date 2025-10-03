-- name: GetUserByID :one
SELECT id, user_id, user_email, `role`, with_role, countries, created_at, updated_at
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE id = @id;

-- name: ListAllUsers :many
SELECT id, user_id, user_email, `role`, countries, created_at
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: GetUserByEmail :one
SELECT id, user_id, user_email, `role`, with_role, countries
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE user_email = @email AND deleted_at IS NULL;

-- name: ListUsersWithCountries :many
SELECT id, user_id, user_email, countries
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE countries IS NOT NULL AND deleted_at IS NULL
ORDER BY user_email;

-- name: GetUsersByRole :many
SELECT id, user_id, user_email, `role`, countries
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE `role` = @role_name AND deleted_at IS NULL
ORDER BY user_email;

-- name: CountUsers :one
SELECT COUNT(*) as total_users
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE deleted_at IS NULL;

-- name: GetUsersWithCountryArray :many
SELECT id, user_email, ARRAY_LENGTH(countries) as country_count, countries
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE countries IS NOT NULL AND deleted_at IS NULL
ORDER BY country_count DESC;

-- name: GetRecentUsers :many
SELECT id, user_id, user_email, `role`, countries, created_at
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT 10;
