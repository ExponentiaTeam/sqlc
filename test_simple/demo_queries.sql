-- Test: SELECT * expansion with qualified table
-- name: GetTiendasExpanded :many
SELECT stg_LORWEB.lorweb_maestro_QTiendas.* FROM stg_LORWEB.lorweb_maestro_QTiendas WHERE (deleted_at IS NULL OR deleted_at < '0002-01-02') ORDER BY id ASC NULLS FIRST LIMIT ?;

-- Test: COALESCE with aggregation
-- name: GetLorwebStats :one
SELECT
    COALESCE(COUNT(*), 0) as total_count,
    COALESCE(MIN(id), 0) as min_id,
    COALESCE(MAX(id), 0) as max_id
FROM stg_LORWEB.lorweb_maestro_QTiendas
WHERE deleted_at IS NULL;

-- Test: GROUP BY
-- name: GetDeletionStatus :many
SELECT
    CASE WHEN deleted_at IS NULL THEN 'active' ELSE 'deleted' END as status,
    COUNT(*) as count
FROM stg_LORWEB.lorweb_maestro_QTiendas
GROUP BY status;

-- Test: Multiple parameters with LIMIT/OFFSET
-- name: GetTiendasPaginated :many
SELECT id, deleted_at
FROM stg_LORWEB.lorweb_maestro_QTiendas
WHERE id > ?
ORDER BY id ASC
LIMIT ? OFFSET ?;
