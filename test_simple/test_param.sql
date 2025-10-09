-- name: TestParam :many
SELECT id, name
FROM test_crud.products
WHERE category = ?;
