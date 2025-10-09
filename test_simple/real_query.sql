-- name: GetTiendas :many
SELECT stg_LORWEB.lorweb_maestro_QTiendas.*
FROM stg_LORWEB.lorweb_maestro_QTiendas
WHERE (deleted_at IS NULL OR deleted_at < '0002-01-02')
ORDER BY id ASC NULLS FIRST
LIMIT ?
OFFSET ?
