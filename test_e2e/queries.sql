-- End-to-end test queries for BigQuery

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
