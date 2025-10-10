-- Simplified seed data for BigQuery end-to-end testing
-- Dataset: sqlce2etest
-- Project: gifted-airway-459807-s9

-- Delete existing data first
DELETE FROM sqlce2etest.users WHERE true;
DELETE FROM sqlce2etest.products WHERE true;
DELETE FROM sqlce2etest.orders WHERE true;
DELETE FROM sqlce2etest.type_tests WHERE true;

-- Insert test users
INSERT INTO sqlce2etest.users (id, username, email, created_at, is_active)
VALUES (1, 'alice', 'alice@example.com', TIMESTAMP('2024-01-15 10:30:00'), true);

INSERT INTO sqlce2etest.users (id, username, email, created_at, is_active)
VALUES (2, 'bob', 'bob@example.com', TIMESTAMP('2024-02-20 14:45:00'), true);

INSERT INTO sqlce2etest.users (id, username, email, created_at, is_active)
VALUES (3, 'charlie', 'charlie@example.com', TIMESTAMP('2024-03-10 09:15:00'), false);

-- Insert test products with ARRAY and JSON columns
INSERT INTO sqlce2etest.products (
    id, name, description, price, stock_quantity, category, is_active,
    created_at, updated_at,
    tags, related_product_ids, specifications
)
VALUES (
    1,
    'Laptop Pro 15',
    'High-performance laptop for developers',
    NUMERIC '1299.99',
    50,
    'electronics',
    true,
    TIMESTAMP('2024-01-01 00:00:00'),
    TIMESTAMP('2024-01-15 10:00:00'),
    ['electronics', 'computers', 'sale', 'featured'],
    [2, 3],
    JSON '{"cpu": "Intel i7", "ram": "16GB", "storage": "512GB SSD", "screen": "15.6 inch"}'
);

INSERT INTO sqlce2etest.products (
    id, name, description, price, stock_quantity, category, is_active,
    created_at, updated_at,
    tags, related_product_ids, specifications
)
VALUES (
    2,
    'Wireless Mouse',
    'Ergonomic wireless mouse with 7 buttons',
    NUMERIC '29.99',
    200,
    'accessories',
    true,
    TIMESTAMP('2024-01-05 00:00:00'),
    TIMESTAMP('2024-02-01 12:00:00'),
    ['electronics', 'accessories', 'wireless'],
    [1, 4],
    JSON '{"dpi": 1600, "buttons": 7, "battery": "AA", "wireless": true}'
);

-- Insert test orders
INSERT INTO sqlce2etest.orders (id, user_id, product_id, quantity, total_price, status, created_at)
VALUES (1, 1, 1, 1, NUMERIC '1299.99', 'completed', TIMESTAMP('2024-01-16 11:00:00'));

INSERT INTO sqlce2etest.orders (id, user_id, product_id, quantity, total_price, status, created_at)
VALUES (2, 1, 2, 2, NUMERIC '59.98', 'completed', TIMESTAMP('2024-01-16 11:05:00'));

-- Insert comprehensive type test (Row 1: All fields populated)
INSERT INTO sqlce2etest.type_tests (
    required_int, optional_int,
    required_string, optional_string,
    required_bool, optional_bool,
    required_float, optional_float,
    required_numeric, optional_numeric,
    required_timestamp, optional_timestamp,
    required_date, optional_date,
    required_datetime, optional_datetime,
    required_time, optional_time,
    required_bytes, optional_bytes,
    array_strings, array_ints, array_bools, array_floats, array_timestamps, array_dates,
    json_data,
    location
)
VALUES (
    42, 100,
    'required text', 'optional text',
    true, false,
    3.14159, 2.71828,
    NUMERIC '123.456789', NUMERIC '999.999999',
    TIMESTAMP('2024-01-15 10:30:45'), TIMESTAMP('2024-02-20 14:45:30'),
    DATE('2024-01-15'), DATE('2024-02-20'),
    DATETIME('2024-01-15 10:30:45'), DATETIME('2024-02-20 14:45:30'),
    TIME('10:30:45'), TIME('14:45:30'),
    B'hello', B'world',
    ['tag1', 'tag2', 'tag3'],
    [1, 2, 3, 4, 5],
    [true, false, true],
    [1.1, 2.2, 3.3],
    [TIMESTAMP '2024-01-01 00:00:00', TIMESTAMP '2024-06-01 12:00:00'],
    [DATE '2024-01-01', DATE '2024-12-31'],
    JSON '{"name": "test", "value": 123, "active": true, "tags": ["a", "b", "c"]}',
    ST_GEOGPOINT(-122.4194, 37.7749)
);
