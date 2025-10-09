-- CREATE: Insert a new product
-- name: CreateProduct :exec
INSERT INTO test_crud.products (
    id, name, description, price, stock_quantity, category, is_active, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP()
);

-- CREATE: Insert multiple products (batch insert)
-- name: CreateProducts :exec
INSERT INTO test_crud.products (
    id, name, description, price, stock_quantity, category, is_active, created_at, updated_at
) VALUES
    (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP()),
    (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP());

-- READ: Get product by ID
-- name: GetProduct :one
SELECT test_crud.products.* FROM test_crud.products WHERE id = ?;

-- READ: List all active products
-- name: ListActiveProducts :many
SELECT id, name, price, stock_quantity, category
FROM test_crud.products
WHERE is_active = TRUE
ORDER BY name ASC;

-- READ: List products by category with pagination
-- name: ListProductsByCategory :many
SELECT id, name, description, price, stock_quantity, category, is_active, created_at, updated_at
FROM test_crud.products
WHERE category = ? AND is_active = TRUE
ORDER BY price ASC
LIMIT ? OFFSET ?;

-- READ: Search products by name
-- name: SearchProducts :many
SELECT id, name, description, price
FROM test_crud.products
WHERE name LIKE ? AND is_active = TRUE
ORDER BY name;

-- UPDATE: Update product price and stock
-- name: UpdateProductStock :exec
UPDATE test_crud.products
SET
    price = ?,
    stock_quantity = ?,
    updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- UPDATE: Deactivate product
-- name: DeactivateProduct :exec
UPDATE test_crud.products
SET
    is_active = FALSE,
    updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- UPDATE: Update product details
-- name: UpdateProduct :exec
UPDATE test_crud.products
SET
    name = ?,
    description = ?,
    price = ?,
    stock_quantity = ?,
    category = ?,
    updated_at = CURRENT_TIMESTAMP()
WHERE id = ?;

-- DELETE: Delete a product by ID
-- name: DeleteProduct :exec
DELETE FROM test_crud.products WHERE id = ?;

-- DELETE: Delete inactive products
-- name: DeleteInactiveProducts :exec
DELETE FROM test_crud.products WHERE is_active = FALSE;

-- DELETE: Delete products by category
-- name: DeleteProductsByCategory :exec
DELETE FROM test_crud.products WHERE category = ?;
