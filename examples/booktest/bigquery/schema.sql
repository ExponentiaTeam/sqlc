CREATE TABLE authors (
  author_id INT64 NOT NULL,
  name STRING NOT NULL
);

-- book_type valid values: 'FICTION', 'NONFICTION'
CREATE TABLE books (
  book_id INT64 NOT NULL,
  author_id INT64 NOT NULL,
  isbn STRING NOT NULL,
  book_type STRING NOT NULL,
  title STRING NOT NULL,
  year INT64 NOT NULL,
  available TIMESTAMP NOT NULL,
  tags ARRAY<STRING> NOT NULL
);
