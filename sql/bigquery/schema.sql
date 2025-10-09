-- Schema for lorweb_internal_users table from real BigQuery database
-- Project: gifted-airway-459807-s9
-- Dataset: stg_LORWEB

CREATE TABLE `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users (
	id STRING,
	created_at TIMESTAMP,
	updated_at TIMESTAMP,
	deleted_at TIMESTAMP,
	user_id STRING,
	`role` STRING,
	user_email STRING,
	with_role STRING,
	countries ARRAY<STRING>
);
