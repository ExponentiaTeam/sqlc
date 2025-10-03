-- Simple BigQuery schema for Checkpoint 1 validation
-- Single CREATE TABLE statement to test DDL parsing

CREATE TABLE users (
	id STRING,
	name STRING,
	email STRING,
	created_at TIMESTAMP
);
