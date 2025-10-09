-- Seed data for BigQuery Playground
-- Run this to populate your test database with sample data

-- Insert sample users
INSERT INTO sqlce2etest.users (id, username, email, created_at, is_active)
VALUES
  (1, 'alice', 'alice@example.com', CURRENT_TIMESTAMP(), true),
  (2, 'bob', 'bob@example.com', CURRENT_TIMESTAMP(), true),
  (3, 'charlie', 'charlie@example.com', CURRENT_TIMESTAMP(), false);

-- Insert sample products
INSERT INTO sqlce2etest.products (id, name, description, price, stock_quantity, category, is_active, created_at, updated_at)
VALUES
  (1, 'Laptop', 'High-performance laptop', 999.99, 10, 'Electronics', true, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP()),
  (2, 'Mouse', 'Wireless mouse', 29.99, 50, 'Electronics', true, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP()),
  (3, 'Keyboard', 'Mechanical keyboard', 79.99, 30, 'Electronics', true, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP()),
  (4, 'Monitor', '27-inch 4K monitor', 399.99, 15, 'Electronics', true, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP()),
  (5, 'Desk Chair', 'Ergonomic office chair', 249.99, 20, 'Furniture', true, CURRENT_TIMESTAMP(), CURRENT_TIMESTAMP());

-- Insert sample orders
INSERT INTO sqlce2etest.orders (id, user_id, product_id, quantity, total_price, status, created_at)
VALUES
  (1, 1, 1, 1, 999.99, 'delivered', CURRENT_TIMESTAMP()),
  (2, 1, 2, 2, 59.98, 'shipped', CURRENT_TIMESTAMP()),
  (3, 2, 3, 1, 79.99, 'pending', CURRENT_TIMESTAMP()),
  (4, 2, 4, 1, 399.99, 'delivered', CURRENT_TIMESTAMP()),
  (5, 1, 5, 1, 249.99, 'processing', CURRENT_TIMESTAMP());
