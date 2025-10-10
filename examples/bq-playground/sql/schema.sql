-- End-to-end test schema for BigQuery
-- Dataset: sqlce2etest
-- Project: gifted-airway-459807-s9

-- Users table
CREATE TABLE IF NOT EXISTS sqlce2etest.users (
    id INT64 NOT NULL,
    username STRING NOT NULL,
    email STRING NOT NULL,
    created_at TIMESTAMP NOT NULL,
    is_active BOOL NOT NULL
);

-- Products table
CREATE TABLE IF NOT EXISTS sqlce2etest.products (
    id INT64 NOT NULL,
    name STRING NOT NULL,
    description STRING,
    price NUMERIC NOT NULL,
    stock_quantity INT64 NOT NULL,
    category STRING NOT NULL,
    is_active BOOL NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    -- New: ARRAY and JSON columns
    tags ARRAY<STRING>,              -- Product tags (e.g., ["electronics", "sale"])
    related_product_ids ARRAY<INT64>, -- Related product IDs
    specifications JSON               -- Product specifications as JSON
);

-- Orders table
CREATE TABLE IF NOT EXISTS sqlce2etest.orders (
    id INT64 NOT NULL,
    user_id INT64 NOT NULL,
    product_id INT64 NOT NULL,
    quantity INT64 NOT NULL,
    total_price NUMERIC NOT NULL,
    status STRING NOT NULL,
    created_at TIMESTAMP NOT NULL
);

-- Type testing table - tests all basic BigQuery types with NOT NULL and nullable variants
CREATE TABLE IF NOT EXISTS sqlce2etest.type_tests (
    -- INT64 tests
    required_int INT64 NOT NULL,
    optional_int INT64,

    -- STRING tests
    required_string STRING NOT NULL,
    optional_string STRING,

    -- BOOL tests
    required_bool BOOL NOT NULL,
    optional_bool BOOL,

    -- FLOAT64 tests
    required_float FLOAT64 NOT NULL,
    optional_float FLOAT64,

    -- NUMERIC tests
    required_numeric NUMERIC NOT NULL,
    optional_numeric NUMERIC,

    -- TIMESTAMP tests
    required_timestamp TIMESTAMP NOT NULL,
    optional_timestamp TIMESTAMP,

    -- DATE tests
    required_date DATE NOT NULL,
    optional_date DATE,

    -- DATETIME tests
    required_datetime DATETIME NOT NULL,
    optional_datetime DATETIME,

    -- TIME tests
    required_time TIME NOT NULL,
    optional_time TIME,

    -- BYTES tests
    required_bytes BYTES NOT NULL,
    optional_bytes BYTES,

    -- ARRAY tests (various element types)
    array_strings ARRAY<STRING>,
    array_ints ARRAY<INT64>,
    array_bools ARRAY<BOOL>,
    array_floats ARRAY<FLOAT64>,
    array_timestamps ARRAY<TIMESTAMP>,
    array_dates ARRAY<DATE>,

    -- JSON test
    json_data JSON,

    -- GEOGRAPHY test
    location GEOGRAPHY
);
