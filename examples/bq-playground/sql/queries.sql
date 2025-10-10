-- End-to-end test queries for BigQuery

-- name: TestOne :one
SELECT * FROM sqlce2etest.users LIMIT 1;

-- name: SelectAlice :one
SELECT * FROM sqlce2etest.users WHERE username = 'alice';

-- name: SelectBob :one
SELECT * FROM sqlce2etest.users WHERE username = 'bob';

-- name: SelectActiveUsers :many
SELECT * FROM sqlce2etest.users WHERE is_active = TRUE;

-- name: SelectInactiveUsers :many
SELECT * FROM sqlce2etest.users WHERE is_active = FALSE;

-- name: SelectByActivity :many
SELECT * FROM sqlce2etest.users WHERE is_active =  ?;

-- name: SelectProductsByIsActive :many
SELECT * FROM sqlce2etest.products WHERE is_active =  ?;

-- name: GetUser :one
SELECT * FROM sqlce2etest.users WHERE id = ?;

-- name: ListUsers :many
SELECT id, username, email FROM sqlce2etest.users
WHERE is_active = TRUE
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: CreateUser :exec
INSERT INTO sqlce2etest.users (id, username, email, is_active)
VALUES (?, ?, ?, ?);

-- name: UpdateUser :exec
UPDATE sqlce2etest.users
SET username = ?, email = ?
WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM sqlce2etest.users WHERE id = ?;

-- name: GetProduct :one
SELECT * FROM sqlce2etest.products WHERE id = ?;

-- name: ListProducts :many
SELECT id, name, price, stock_quantity
FROM sqlce2etest.products
WHERE category = ? AND is_active = TRUE
ORDER BY name ASC;

-- name: ListProductsByPriceRange :many
SELECT id, name, description, price, category
FROM sqlce2etest.products
WHERE price >= ? AND price <= ? AND is_active = TRUE
ORDER BY price ASC;

-- name: CreateProduct :exec
INSERT INTO sqlce2etest.products (id, name, description, price, stock_quantity, category, is_active)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdateProductStock :exec
UPDATE sqlce2etest.products
SET stock_quantity = ?, updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- name: DeleteProduct :exec
DELETE FROM sqlce2etest.products WHERE id = ?;

-- name: CreateOrder :exec
INSERT INTO sqlce2etest.orders (id, user_id, product_id, quantity, total_price, status)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetOrder :one
SELECT * FROM sqlce2etest.orders WHERE id = ?;

-- name: ListUserOrders :many
SELECT o.id, o.quantity, o.total_price, o.status, o.created_at,
       p.name as product_name, p.price as product_price
FROM sqlce2etest.orders o
JOIN sqlce2etest.products p ON o.product_id = p.id
WHERE o.user_id = ?
ORDER BY o.created_at DESC;

-- Type testing queries - test parameter handling for all basic types

-- name: InsertTypeTest :exec
INSERT INTO sqlce2etest.type_tests (
    required_int, optional_int,
    required_string, optional_string,
    required_bool, optional_bool,
    required_float, optional_float,
    required_numeric, optional_numeric,
    required_timestamp, optional_timestamp,
    required_date, optional_date,
    required_datetime, optional_datetime,
    required_time, optional_time,
    required_bytes, optional_bytes
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: SelectByRequiredInt :many
SELECT * FROM sqlce2etest.type_tests WHERE required_int = ?;

-- name: SelectByOptionalInt :many
SELECT * FROM sqlce2etest.type_tests WHERE optional_int = ?;

-- name: SelectByRequiredString :many
SELECT * FROM sqlce2etest.type_tests WHERE required_string = ?;

-- name: SelectByOptionalString :many
SELECT * FROM sqlce2etest.type_tests WHERE optional_string = ?;

-- name: SelectByRequiredBool :many
SELECT * FROM sqlce2etest.type_tests WHERE required_bool = ?;

-- name: SelectByOptionalBool :many
SELECT * FROM sqlce2etest.type_tests WHERE optional_bool = ?;

-- name: SelectByRequiredFloat :many
SELECT * FROM sqlce2etest.type_tests WHERE required_float = ?;

-- name: SelectByOptionalFloat :many
SELECT * FROM sqlce2etest.type_tests WHERE optional_float = ?;

-- name: SelectByRequiredNumeric :many
SELECT * FROM sqlce2etest.type_tests WHERE required_numeric = ?;

-- name: SelectByOptionalNumeric :many
SELECT * FROM sqlce2etest.type_tests WHERE optional_numeric = ?;

-- name: SelectByRequiredTimestamp :many
SELECT * FROM sqlce2etest.type_tests WHERE required_timestamp = ?;

-- name: SelectByOptionalTimestamp :many
SELECT * FROM sqlce2etest.type_tests WHERE optional_timestamp = ?;

-- UPDATE queries to test parameter handling with all basic types

-- name: UpdateRequiredInt :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE required_int = ?;

-- name: UpdateOptionalInt :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE optional_int = ?;

-- name: UpdateRequiredBool :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE required_bool = ?;

-- name: UpdateOptionalBool :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE optional_bool = ?;

-- name: UpdateRequiredString :exec
UPDATE sqlce2etest.type_tests
SET required_int = ?
WHERE required_string = ?;

-- name: UpdateOptionalString :exec
UPDATE sqlce2etest.type_tests
SET required_int = ?
WHERE optional_string = ?;

-- name: UpdateRequiredFloat :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE required_float = ?;

-- name: UpdateOptionalFloat :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE optional_float = ?;

-- name: UpdateRequiredNumeric :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE required_numeric = ?;

-- name: UpdateOptionalNumeric :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE optional_numeric = ?;

-- name: UpdateRequiredTimestamp :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE required_timestamp = ?;

-- name: UpdateOptionalTimestamp :exec
UPDATE sqlce2etest.type_tests
SET required_string = ?
WHERE optional_timestamp = ?;

-- name: UpdateMultipleOptionalTypes :exec
UPDATE sqlce2etest.type_tests
SET optional_string = ?,
    optional_int = ?,
    optional_bool = ?
WHERE required_int = ?;

-- NEW: ARRAY and JSON type testing queries

-- name: GetProductWithArraysAndJSON :one
SELECT id, name, description, price, tags, related_product_ids, specifications
FROM sqlce2etest.products
WHERE id = ?;

-- name: ListProductsByTag :many
SELECT id, name, price, tags
FROM sqlce2etest.products
WHERE ? IN UNNEST(tags)
ORDER BY name ASC;

-- name: ListProductsByMultipleTags :many
SELECT id, name, price, tags
FROM sqlce2etest.products
WHERE tags IS NOT NULL
ORDER BY name ASC;

-- name: GetProductJSON :one
SELECT id, name, specifications
FROM sqlce2etest.products
WHERE id = ?;

-- name: ListProductsWithRelated :many
SELECT p1.id, p1.name, p1.related_product_ids,
       ARRAY(
         SELECT p2.name
         FROM sqlce2etest.products p2
         WHERE p2.id IN UNNEST(p1.related_product_ids)
       ) as related_names
FROM sqlce2etest.products p1
WHERE p1.id = ?;
