-- name: TestParamsNamed :many
SELECT id, name, description, price, stock_quantity, category, is_active, created_at, updated_at
FROM test_crud.products
WHERE category = @category AND is_active = TRUE
ORDER BY price ASC
LIMIT @limit OFFSET @offset;
