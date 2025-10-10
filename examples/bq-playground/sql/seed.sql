-- Seed data for BigQuery end-to-end testing
-- Dataset: sqlce2etest
-- Project: gifted-airway-459807-s9

-- Insert test users
INSERT INTO sqlce2etest.users (id, username, email, created_at, is_active) VALUES
(1, 'alice', 'alice@example.com', TIMESTAMP('2024-01-15 10:30:00'), true),
(2, 'bob', 'bob@example.com', TIMESTAMP('2024-02-20 14:45:00'), true),
(3, 'charlie', 'charlie@example.com', TIMESTAMP('2024-03-10 09:15:00'), false);

-- Insert test products with ARRAY and JSON columns
INSERT INTO sqlce2etest.products (
    id, name, description, price, stock_quantity, category, is_active,
    created_at, updated_at,
    tags, related_product_ids, specifications
) VALUES
(1,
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
),
(2,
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
),
(3,
 'USB-C Cable',
 '6ft USB-C to USB-C cable',
 NUMERIC '12.99',
 500,
 'accessories',
 true,
 TIMESTAMP('2024-01-10 00:00:00'),
 TIMESTAMP('2024-01-20 08:30:00'),
 ['electronics', 'accessories', 'cables'],
 [1, 2],
 JSON '{"length": "6ft", "type": "USB-C", "speed": "USB 3.1", "power": "100W"}'
),
(4,
 'Mechanical Keyboard',
 'RGB mechanical keyboard with Cherry MX switches',
 NUMERIC '149.99',
 75,
 'accessories',
 true,
 TIMESTAMP('2024-02-01 00:00:00'),
 TIMESTAMP('2024-02-15 16:45:00'),
 ['electronics', 'accessories', 'gaming', 'rgb'],
 [1, 2],
 JSON '{"switches": "Cherry MX Blue", "rgb": true, "layout": "full-size", "wireless": false}'
),
(5,
 'Monitor 27"',
 '4K UHD 27-inch monitor',
 NUMERIC '399.99',
 30,
 'electronics',
 false,
 TIMESTAMP('2024-03-01 00:00:00'),
 TIMESTAMP('2024-03-05 11:20:00'),
 ['electronics', 'monitors', 'discontinued'],
 [1],
 JSON '{"size": "27 inch", "resolution": "3840x2160", "refresh_rate": "60Hz", "panel": "IPS"}'
);

-- Insert test orders
INSERT INTO sqlce2etest.orders (id, user_id, product_id, quantity, total_price, status, created_at) VALUES
(1, 1, 1, 1, NUMERIC '1299.99', 'completed', TIMESTAMP('2024-01-16 11:00:00')),
(2, 1, 2, 2, NUMERIC '59.98', 'completed', TIMESTAMP('2024-01-16 11:05:00')),
(3, 2, 3, 3, NUMERIC '38.97', 'shipped', TIMESTAMP('2024-02-21 15:30:00')),
(4, 2, 4, 1, NUMERIC '149.99', 'processing', TIMESTAMP('2024-02-22 09:15:00')),
(5, 3, 1, 1, NUMERIC '1299.99', 'cancelled', TIMESTAMP('2024-03-11 10:00:00'));

-- Insert comprehensive type tests
INSERT INTO sqlce2etest.type_tests (
    -- INT64 tests
    required_int, optional_int,
    -- STRING tests
    required_string, optional_string,
    -- BOOL tests
    required_bool, optional_bool,
    -- FLOAT64 tests
    required_float, optional_float,
    -- NUMERIC tests
    required_numeric, optional_numeric,
    -- TIMESTAMP tests
    required_timestamp, optional_timestamp,
    -- DATE tests
    required_date, optional_date,
    -- DATETIME tests
    required_datetime, optional_datetime,
    -- TIME tests
    required_time, optional_time,
    -- BYTES tests
    required_bytes, optional_bytes,
    -- ARRAY tests
    array_strings, array_ints, array_bools, array_floats, array_timestamps, array_dates,
    -- JSON test
    json_data,
    -- GEOGRAPHY test
    location
) VALUES
-- Row 1: All fields populated
(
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
    ['tag1', 'tag2', 'tag3'], [1, 2, 3, 4, 5], [true, false, true], [1.1, 2.2, 3.3],
    [TIMESTAMP '2024-01-01 00:00:00', TIMESTAMP '2024-06-01 12:00:00'],
    [DATE '2024-01-01', DATE '2024-12-31'],
    JSON '{"name": "test", "value": 123, "active": true, "tags": ["a", "b", "c"]}',
    ST_GEOGPOINT(-122.4194, 37.7749)  -- San Francisco
),
-- Row 2: Nullable fields set to NULL
(
    99, NULL,
    'another string', NULL,
    false, NULL,
    1.414, NULL,
    NUMERIC '0.000001', NULL,
    TIMESTAMP('2024-03-10 08:15:00'), NULL,
    DATE('2024-03-10'), NULL,
    DATETIME('2024-03-10 08:15:00'), NULL,
    TIME('08:15:00'), NULL,
    B'test', NULL,
    ['single'], [999], [false], [9.99],
    [TIMESTAMP '2024-12-31 23:59:59'],
    [DATE '2024-06-15'],
    JSON '{"empty": false, "count": 0}',
    ST_GEOGPOINT(-73.9857, 40.7484)  -- New York
),
-- Row 3: Arrays with empty values
(
    0, -42,
    '', 'some value',
    true, true,
    0.0, 123.456,
    NUMERIC '0', NUMERIC '9999.99',
    TIMESTAMP('2024-12-31 23:59:59'), TIMESTAMP('2024-01-01 00:00:00'),
    DATE('2024-12-31'), DATE('2024-01-01'),
    DATETIME('2024-12-31 23:59:59'), DATETIME('2024-01-01 00:00:00'),
    TIME('23:59:59'), TIME('00:00:00'),
    B'', B'bytes',
    [], [], [], [], [], [],  -- Empty arrays
    JSON '[]',
    ST_GEOGPOINT(0, 0)  -- Null Island
);
