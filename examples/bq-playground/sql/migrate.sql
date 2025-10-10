-- Migration script to add new columns to existing tables
-- Dataset: sqlce2etest
-- Project: gifted-airway-459807-s9

-- Add ARRAY and JSON columns to products table
ALTER TABLE sqlce2etest.products
ADD COLUMN IF NOT EXISTS tags ARRAY<STRING>,
ADD COLUMN IF NOT EXISTS related_product_ids ARRAY<INT64>,
ADD COLUMN IF NOT EXISTS specifications JSON;

-- Add ARRAY, JSON, and GEOGRAPHY columns to type_tests table
ALTER TABLE sqlce2etest.type_tests
ADD COLUMN IF NOT EXISTS array_strings ARRAY<STRING>,
ADD COLUMN IF NOT EXISTS array_ints ARRAY<INT64>,
ADD COLUMN IF NOT EXISTS array_bools ARRAY<BOOL>,
ADD COLUMN IF NOT EXISTS array_floats ARRAY<FLOAT64>,
ADD COLUMN IF NOT EXISTS array_timestamps ARRAY<TIMESTAMP>,
ADD COLUMN IF NOT EXISTS array_dates ARRAY<DATE>,
ADD COLUMN IF NOT EXISTS json_data JSON,
ADD COLUMN IF NOT EXISTS location GEOGRAPHY;
