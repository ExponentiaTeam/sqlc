-- Schema for lorweb_internal_users table from real BigQuery database
-- Project: gifted-airway-459807-s9
-- Dataset: stg_LORWEB
-- Features ARRAY datatype

CREATE TABLE `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users (
	id STRING(65535) DEFAULT GENERATE_UUID(),
	created_at TIMESTAMP,
	updated_at TIMESTAMP,
	deleted_at TIMESTAMP,
	user_id STRING(65535),
	`role` STRING(65535),
	user_email STRING(65535),
	with_role STRING(37),
	countries ARRAY
);
