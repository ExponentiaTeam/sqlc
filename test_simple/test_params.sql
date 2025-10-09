-- name: TestParams :many
SELECT id, name, description, price, stock_quantity, category, is_active, created_at, updated_at
FROM test_crud.products
WHERE category = ? AND is_active = TRUE
ORDER BY price ASC
LIMIT ? OFFSET ?;
