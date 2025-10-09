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
    updated_at TIMESTAMP NOT NULL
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
