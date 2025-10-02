# BigQuery GoogleSQL Syntax Support

## Overview

BigQuery uses GoogleSQL (formerly known as Standard SQL) as its query language. This document describes sqlc's current support for GoogleSQL syntax and known limitations.

**Status**: The BigQuery engine is experimental. The GoogleSQL parser implementation is in development.

## Supported SQL Features

### DDL Statements

#### CREATE TABLE

Basic table creation is supported:

```sql
CREATE TABLE authors (
  id INT64 NOT NULL,
  name STRING NOT NULL,
  bio STRING
);
```

With ARRAY types:

```sql
CREATE TABLE books (
  book_id INT64 NOT NULL,
  title STRING NOT NULL,
  tags ARRAY<STRING> NOT NULL
);
```

**Currently Not Supported**:
- STRUCT types (limited support)
- Table options (partition, cluster, etc.)
- Temporary tables
- External tables

### DML Statements

#### SELECT

Basic SELECT queries are supported:

```sql
SELECT * FROM authors WHERE id = @id;
SELECT name, bio FROM authors ORDER BY name;
SELECT COUNT(*) FROM books;
```

With JOINs:

```sql
SELECT b.title, a.name
FROM books b
LEFT JOIN authors a ON b.author_id = a.author_id;
```

With aggregation:

```sql
SELECT city, COUNT(*) as count
FROM venues
GROUP BY city
ORDER BY count DESC;
```

**Supported**:
- WHERE clauses
- JOIN operations (INNER, LEFT, RIGHT, FULL)
- ORDER BY
- LIMIT
- GROUP BY
- Aggregate functions (COUNT, SUM, AVG, etc.)
- Subqueries

**Limitations**:
- Complex window functions may not be fully supported
- STRUCT field access syntax is limited

#### INSERT

```sql
INSERT INTO authors (id, name, bio)
VALUES (@id, @name, @bio);
```

With ARRAY values:

```sql
INSERT INTO books (book_id, title, tags)
VALUES (@book_id, @title, @tags);
```

**Currently Not Supported**:
- INSERT with RETURNING clause (BigQuery doesn't support this)
- INSERT from SELECT with complex expressions

#### UPDATE

```sql
UPDATE books
SET title = @title, tags = @tags
WHERE book_id = @book_id;
```

**Supported**:
- Simple UPDATE statements
- Multiple column updates
- WHERE conditions

#### DELETE

```sql
DELETE FROM authors
WHERE id = @id;
```

**Supported**:
- Basic DELETE with WHERE clause

## Data Types

### Numeric Types

| Type | Support | Go Type |
|------|---------|---------|
| INT64 | Full | int64 |
| FLOAT64 | Full | float64 |
| NUMERIC | Full | string |
| BIGNUMERIC | Full | string |

### String and Bytes Types

| Type | Support | Go Type |
|------|---------|---------|
| STRING | Full | string |
| STRING(L) | Partial | string |
| BYTES | Full | []byte |
| BYTES(L) | Partial | []byte |

### Boolean Type

| Type | Support | Go Type |
|------|---------|---------|
| BOOL | Full | bool |

### Date and Time Types

| Type | Support | Go Type |
|------|---------|---------|
| DATE | Full | time.Time |
| DATETIME | Full | time.Time |
| TIME | Full | time.Time |
| TIMESTAMP | Full | time.Time |

### Complex Types

| Type | Support | Go Type | Notes |
|------|---------|---------|-------|
| ARRAY&lt;T&gt; | Partial | []T | Basic types only |
| STRUCT | Limited | - | Not fully implemented |
| GEOGRAPHY | Full | string | Stored as WKT string |
| JSON | Full | string | Stored as JSON string |

## Parameters

### Named Parameters

BigQuery uses `@parameter_name` syntax:

```sql
SELECT * FROM authors WHERE id = @author_id;
```

### sqlc.arg() Function

Alternative parameter syntax:

```sql
SELECT * FROM books WHERE book_id = sqlc.arg(book_id);
```

Both syntaxes are supported and equivalent.

## ARRAY Operations

### ARRAY Literals

ARRAY parameters are supported:

```sql
INSERT INTO books (book_id, title, tags)
VALUES (@book_id, @title, @tags);
```

### UNNEST

UNNEST is commonly used to query array elements:

```sql
SELECT book_id, title
FROM books
WHERE EXISTS(
  SELECT 1 FROM UNNEST(tags) AS tag
  WHERE tag IN UNNEST(@tags)
);
```

**Supported**:
- UNNEST with simple arrays
- IN UNNEST for membership checks
- Array parameter passing

**Limitations**:
- Nested ARRAY types (ARRAY&lt;ARRAY&lt;T&gt;&gt;) not supported
- Complex STRUCT arrays have limited support

## Functions

### Supported Functions

- Aggregate: COUNT, SUM, AVG, MIN, MAX, ARRAY_AGG
- String: CONCAT, SUBSTR, LOWER, UPPER, LENGTH
- Date/Time: CURRENT_TIMESTAMP(), DATE(), TIMESTAMP()
- Mathematical: ABS, CEIL, FLOOR, ROUND, MOD

### Built-in BigQuery Functions

Most standard BigQuery functions are recognized, but complex functions may not be fully type-checked.

## Query Annotations

sqlc's query annotations work with BigQuery:

### :one

Returns a single row:

```sql
-- name: GetAuthor :one
SELECT * FROM authors WHERE id = @id LIMIT 1;
```

### :many

Returns multiple rows:

```sql
-- name: ListAuthors :many
SELECT * FROM authors ORDER BY name;
```

### :exec

Executes without returning rows:

```sql
-- name: CreateAuthor :exec
INSERT INTO authors (id, name) VALUES (@id, @name);
```

### :execresult

Returns execution result:

```sql
-- name: DeleteAuthor :execresult
DELETE FROM authors WHERE id = @id;
```

### :batchexec

Batch execution:

```sql
-- name: CreateBooks :batchexec
INSERT INTO books (book_id, title) VALUES (@book_id, @title);
```

### :batchmany

Batch query:

```sql
-- name: BooksByYear :batchmany
SELECT * FROM books WHERE year = @year;
```

## Identifiers

### Backtick Identifiers

BigQuery supports backtick-quoted identifiers for reserved words or special characters:

```sql
SELECT `order`, `status` FROM `table-name`;
```

**Current Status**: Limited support - use standard identifiers when possible.

### Table Paths

BigQuery supports qualified table names:

```
project.dataset.table
dataset.table
table
```

**Current Status**: Basic support - full path resolution not yet implemented.

## Known Limitations

### Parser

The GoogleSQL parser is currently a placeholder. Full parser integration with ZetaSQL is planned but not yet implemented. This means:

- Complex syntax may not be parsed correctly
- Error messages may not be GoogleSQL-specific
- Some GoogleSQL-specific features may not work

### STRUCT Types

STRUCT types are not fully supported:

```sql
-- Not yet supported
CREATE TABLE records (
  id INT64,
  metadata STRUCT<key STRING, value STRING>
);
```

### Advanced Features

The following BigQuery features are not yet supported:

- Table partitioning and clustering
- User-defined functions (UDFs)
- Scripting statements (BEGIN/END blocks)
- Table wildcards
- Column-level security
- INFORMATION_SCHEMA queries (may work but not optimized)

### PostgreSQL Differences

BigQuery does not support:

- RETURNING clause in INSERT/UPDATE/DELETE
- SERIAL types (use INT64)
- ENUM types (use STRING with constraints)
- Many PostgreSQL-specific extensions

## Best Practices

1. **Use Standard Identifiers**: Avoid backtick identifiers when possible
2. **Simple Types**: Stick to basic types (INT64, STRING, etc.) for best support
3. **Explicit Types**: Always specify types clearly in schema
4. **Test Queries**: Validate generated code compiles and runs correctly
5. **Limit Complexity**: Keep queries simple until full parser is implemented

## Future Improvements

Planned enhancements to BigQuery support:

- Full ZetaSQL parser integration
- Complete STRUCT type support
- Nested ARRAY support
- Table partitioning/clustering awareness
- Enhanced INFORMATION_SCHEMA support

## Resources

- [BigQuery Standard SQL Reference](https://cloud.google.com/bigquery/docs/reference/standard-sql/)
- [GoogleSQL Language Reference](https://cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax)
- [BigQuery Data Types](https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types)
- [sqlc BigQuery Examples](../../examples/)

## Reporting Issues

If you encounter issues with BigQuery support, please report them on the [sqlc GitHub repository](https://github.com/sqlc-dev/sqlc) with:

- Your sqlc.yaml configuration
- The SQL query causing issues
- Expected vs. actual behavior
- BigQuery engine version information
