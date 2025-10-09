-- Test table for CRUD operations
-- This will be used with a separate test connection
CREATE TABLE test_crud.products (
  id INT64,
  name STRING,
  description STRING,
  price FLOAT64,
  stock_quantity INT64,
  category STRING,
  is_active BOOL,
  created_at TIMESTAMP,
  updated_at TIMESTAMP
);
