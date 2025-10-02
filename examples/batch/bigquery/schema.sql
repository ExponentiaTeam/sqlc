-- BigQuery schema for batch operations example

CREATE TABLE authors (
  author_id INT64 NOT NULL,
  name STRING NOT NULL
);

CREATE TABLE books (
  book_id INT64 NOT NULL,
  author_id INT64 NOT NULL,
  isbn STRING NOT NULL,
  book_type STRING NOT NULL, -- 'FICTION' or 'NONFICTION'
  title STRING NOT NULL,
  year INT64 NOT NULL,
  available TIMESTAMP NOT NULL,
  tags ARRAY<STRING>
);
