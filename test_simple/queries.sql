-- name: GetAllUsers :many
SELECT * FROM stg_LORWEB.lorweb_internal_users;

-- name: GetUserByID :one
SELECT string_field_0
FROM stg_LORWEB.lorweb_internal_users
WHERE string_field_0 = @user_id;
