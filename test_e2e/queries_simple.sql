-- Example of simple, explicit update queries that work RIGHT NOW
-- This is the recommended pattern until we fix the driver sql.Null* issue

-- name: UpdateUserEmail :exec
UPDATE sqlce2etest.users
SET email = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- name: UpdateUserUsername :exec
UPDATE sqlce2etest.users
SET username = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- name: UpdateUserEmailAndUsername :exec
UPDATE sqlce2etest.users
SET email = ?, username = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- name: UpdateUserActive :exec
UPDATE sqlce2etest.users
SET is_active = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- For products
-- name: UpdateProductPrice :exec
UPDATE sqlce2etest.products
SET price = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- name: UpdateProductStock :exec
UPDATE sqlce2etest.products
SET stock_quantity = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- name: UpdateProductPriceAndStock :exec
UPDATE sqlce2etest.products
SET price = ?, stock_quantity = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- This pattern works because:
-- 1. All parameters use plain types (no sql.Null*)
-- 2. Each query is explicit and clear
-- 3. Type-safe at compile time
-- 4. Works with viant/bigquery driver RIGHT NOW
--
-- Later, when we fix sql.Null* support, we can add:
-- -- name: UpdateUserPartial :exec
-- UPDATE sqlce2etest.users
-- SET
--   email = COALESCE(sqlc.narg('email'), email),
--   username = COALESCE(sqlc.narg('username'), username),
--   is_active = COALESCE(sqlc.narg('is_active'), is_active),
--   updated_at = CURRENT_TIMESTAMP()
-- WHERE id = sqlc.arg('id');
