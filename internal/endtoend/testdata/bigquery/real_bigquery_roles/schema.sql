-- Schema for lorweb_internal_roles table from real BigQuery database
-- Project: gifted-airway-459807-s9
-- Dataset: stg_LORWEB
-- Features JSON datatype

CREATE TABLE `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles (
	id STRING(65535) NOT NULL,
	name STRING(65535) NOT NULL,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP,
	menus JSON(65535)
);
