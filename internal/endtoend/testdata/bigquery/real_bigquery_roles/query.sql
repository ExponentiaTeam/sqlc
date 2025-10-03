-- name: GetRoleByID :one
SELECT id, name, created_at, updated_at, deleted_at, menus
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles
WHERE id = @id;

-- name: ListAllRoles :many
SELECT id, name, created_at, updated_at, menus
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles
WHERE deleted_at IS NULL
ORDER BY name;

-- name: GetRoleByName :one
SELECT id, name, created_at, updated_at, menus
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles
WHERE name = @role_name AND deleted_at IS NULL;

-- name: ListRolesWithMenus :many
SELECT id, name, menus
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles
WHERE menus IS NOT NULL AND deleted_at IS NULL
ORDER BY name;

-- name: GetRoleMenusAsString :many
SELECT id, name, TO_JSON_STRING(menus) as menus_json
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles
WHERE deleted_at IS NULL
ORDER BY name;

-- name: CountRoles :one
SELECT COUNT(*) as total_roles
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles
WHERE deleted_at IS NULL;

-- name: GetRecentRoles :many
SELECT id, name, created_at, menus
FROM `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT 10;
