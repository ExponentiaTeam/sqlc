-- name: GetAuthor :one
SELECT * FROM authors
WHERE author_id = @author_id;

-- name: GetBook :one
SELECT * FROM books
WHERE book_id = @book_id;

-- name: DeleteBook :exec
DELETE FROM books
WHERE book_id = @book_id;

-- name: BooksByTitleYear :many
SELECT * FROM books
WHERE title = @title AND year = @year;

-- name: BooksByTags :many
SELECT
  book_id,
  title,
  name,
  isbn,
  tags
FROM books
LEFT JOIN authors ON books.author_id = authors.author_id
WHERE EXISTS(
  SELECT 1 FROM UNNEST(tags) AS tag
  WHERE tag IN UNNEST(@tags)
);

-- name: CreateAuthor :exec
INSERT INTO authors (author_id, name)
VALUES (@author_id, @name);

-- name: CreateBook :exec
INSERT INTO books (
    book_id,
    author_id,
    isbn,
    book_type,
    title,
    year,
    available,
    tags
) VALUES (
    @book_id,
    @author_id,
    @isbn,
    @book_type,
    @title,
    @year,
    @available,
    @tags
);

-- name: UpdateBook :exec
UPDATE books
SET title = @title, tags = @tags
WHERE book_id = @book_id;

-- name: UpdateBookISBN :exec
UPDATE books
SET title = @title, tags = @tags, isbn = @isbn
WHERE book_id = @book_id;
