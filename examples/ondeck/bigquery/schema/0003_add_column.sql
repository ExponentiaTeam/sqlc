-- BigQuery migration: Rename venues to venue and add created_at column
-- Note: BigQuery DDL operations are applied in order

ALTER TABLE venues RENAME TO venue;
ALTER TABLE venue ADD COLUMN created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP();
ALTER TABLE venue DROP COLUMN dropped;
