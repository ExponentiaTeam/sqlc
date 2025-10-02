CREATE TABLE products (
  id INT64 NOT NULL,
  name STRING NOT NULL,
  tags ARRAY<STRING> NOT NULL,
  categories ARRAY<STRING> NOT NULL,
  prices ARRAY<NUMERIC> NOT NULL,
  features ARRAY<STRING>
);

CREATE TABLE events (
  id INT64 NOT NULL,
  event_type STRING NOT NULL,
  user_ids ARRAY<INT64> NOT NULL,
  timestamps ARRAY<TIMESTAMP> NOT NULL,
  metadata ARRAY<STRING>
);
