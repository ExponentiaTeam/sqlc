-- BigQuery batch operations example

-- name: GetAuthor :one
SELECT * FROM authors
WHERE author_id = @author_id;

-- name: DeleteBookExecResult :execresult
DELETE FROM books
WHERE book_id = @book_id;

-- name: DeleteBook :batchexec
DELETE FROM books
WHERE book_id = @book_id;

-- name: DeleteBookNamedFunc :batchexec
DELETE FROM books
WHERE book_id = sqlc.arg(book_id);

-- name: DeleteBookNamedSign :batchexec
DELETE FROM books
WHERE book_id = @book_id;

-- name: BooksByYear :batchmany
SELECT * FROM books
WHERE year = @year;

-- Note: BigQuery doesn't support RETURNING clause like PostgreSQL
-- name: CreateAuthor :exec
INSERT INTO authors (author_id, name)
VALUES (@author_id, @name);

-- name: CreateBook :batchexec
INSERT INTO books (book_id, author_id, isbn, book_type, title, year, available, tags)
VALUES (@book_id, @author_id, @isbn, @book_type, @title, @year, @available, @tags);

-- name: UpdateBook :batchexec
UPDATE books
SET
  title = @title,
  tags = @tags
WHERE book_id = @book_id;

-- name: UpdateBookYear :batchexec
UPDATE books
SET year = @year
WHERE book_id = @book_id;
