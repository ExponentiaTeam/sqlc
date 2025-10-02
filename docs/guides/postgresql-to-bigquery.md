# Migration Guide: PostgreSQL to BigQuery

## Overview

This guide helps you migrate sqlc projects from PostgreSQL to BigQuery. While both databases support SQL, there are important differences in syntax, data types, and features.

## Configuration Changes

### PostgreSQL Configuration

```yaml
version: "2"
sql:
  - schema: "schema.sql"
    queries: "query.sql"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "db"
```

### BigQuery Configuration

```yaml
version: "2"
sql:
  - schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    gen:
      go:
        package: "db"
        out: "db"
```

Simply change `engine: "postgresql"` to `engine: "bigquery"`.

## Data Type Mapping

### Numeric Types

| PostgreSQL | BigQuery | Notes |
|-----------|----------|-------|
| INTEGER, INT | INT64 | BigQuery only has 64-bit integers |
| BIGINT | INT64 | Direct equivalent |
| SMALLINT | INT64 | BigQuery doesn't have smaller integers |
| SERIAL, BIGSERIAL | INT64 | No auto-increment; use application logic |
| REAL | FLOAT64 | BigQuery uses 64-bit floats |
| DOUBLE PRECISION | FLOAT64 | Direct equivalent |
| NUMERIC, DECIMAL | NUMERIC | Similar precision support |

### String Types

| PostgreSQL | BigQuery | Notes |
|-----------|----------|-------|
| TEXT | STRING | Direct equivalent |
| VARCHAR(n) | STRING(n) | BigQuery supports length parameter |
| CHAR(n) | STRING(n) | No fixed-length in BigQuery |
| BYTEA | BYTES | Direct equivalent |

### Boolean Type

| PostgreSQL | BigQuery | Notes |
|-----------|----------|-------|
| BOOLEAN | BOOL | Direct equivalent |

### Date and Time Types

| PostgreSQL | BigQuery | Notes |
|-----------|----------|-------|
| DATE | DATE | Direct equivalent |
| TIMESTAMP | TIMESTAMP | Similar but timezone handling differs |
| TIMESTAMP WITH TIME ZONE | TIMESTAMP | BigQuery TIMESTAMP is always UTC |
| TIME | TIME | Direct equivalent |
| TIMESTAMPTZ | TIMESTAMP | Convert to UTC |

### Complex Types

| PostgreSQL | BigQuery | Notes |
|-----------|----------|-------|
| ARRAY | ARRAY&lt;T&gt; | Similar but syntax differs |
| JSON, JSONB | JSON | BigQuery has native JSON type |
| HSTORE | STRUCT or JSON | No direct equivalent |
| ENUM | STRING | Use STRING with application validation |
| UUID | STRING | Store as STRING |

## Schema Migration Examples

### Simple Table

**PostgreSQL**:
```sql
CREATE TABLE authors (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  bio TEXT
);
```

**BigQuery**:
```sql
CREATE TABLE authors (
  id INT64 NOT NULL,
  name STRING NOT NULL,
  bio STRING
);
```

**Changes**:
- SERIAL → INT64 (handle ID generation in application)
- TEXT → STRING
- Remove PRIMARY KEY (BigQuery has different constraint model)

### Table with ARRAY

**PostgreSQL**:
```sql
CREATE TABLE books (
  id SERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  tags TEXT[] NOT NULL
);
```

**BigQuery**:
```sql
CREATE TABLE books (
  id INT64 NOT NULL,
  title STRING NOT NULL,
  tags ARRAY<STRING> NOT NULL
);
```

**Changes**:
- TEXT[] → ARRAY&lt;STRING&gt;
- SERIAL → INT64

### Table with JSONB

**PostgreSQL**:
```sql
CREATE TABLE events (
  id SERIAL PRIMARY KEY,
  data JSONB NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**BigQuery**:
```sql
CREATE TABLE events (
  id INT64 NOT NULL,
  data JSON NOT NULL,
  created_at TIMESTAMP
);
```

**Changes**:
- JSONB → JSON
- TIMESTAMP WITH TIME ZONE → TIMESTAMP
- Remove DEFAULT clause (handle in application)

## Query Migration

### Parameters

**PostgreSQL** (numbered parameters):
```sql
-- name: GetAuthor :one
SELECT * FROM authors WHERE id = $1;
```

**BigQuery** (named parameters):
```sql
-- name: GetAuthor :one
SELECT * FROM authors WHERE id = @id;
```

### INSERT with RETURNING

**PostgreSQL**:
```sql
-- name: CreateAuthor :one
INSERT INTO authors (name, bio)
VALUES ($1, $2)
RETURNING id;
```

**BigQuery** (RETURNING not supported):
```sql
-- name: CreateAuthor :exec
INSERT INTO authors (id, name, bio)
VALUES (@id, @name, @bio);
```

**Changes**:
- Generate ID in application before INSERT
- Use `:exec` instead of `:one`
- No RETURNING clause

### ARRAY Operations

**PostgreSQL**:
```sql
-- name: BooksByTags :many
SELECT * FROM books
WHERE tags && $1::text[];
```

**BigQuery**:
```sql
-- name: BooksByTags :many
SELECT * FROM books
WHERE EXISTS(
  SELECT 1 FROM UNNEST(tags) AS tag
  WHERE tag IN UNNEST(@tags)
);
```

**Changes**:
- PostgreSQL array operators (&&) → UNNEST with EXISTS
- Cast syntax (::) not needed

### LIMIT and OFFSET

**PostgreSQL**:
```sql
-- name: ListAuthors :many
SELECT * FROM authors
ORDER BY name
LIMIT $1 OFFSET $2;
```

**BigQuery**:
```sql
-- name: ListAuthors :many
SELECT * FROM authors
ORDER BY name
LIMIT @limit OFFSET @offset;
```

**Changes**:
- $1, $2 → @limit, @offset (named parameters)

## Common Migration Patterns

### Auto-increment IDs

**PostgreSQL Approach**:
- Use SERIAL type
- Database generates IDs automatically

**BigQuery Approach**:
- Use INT64 type
- Generate IDs in application (UUID, snowflake, etc.)

```go
// Application code
id := generateID() // Your ID generation logic
err := queries.CreateAuthor(ctx, db.CreateAuthorParams{
    ID:   id,
    Name: "John Doe",
})
```

### Default Values

**PostgreSQL**:
```sql
CREATE TABLE events (
  id SERIAL PRIMARY KEY,
  created_at TIMESTAMP DEFAULT NOW()
);
```

**BigQuery**:
```sql
CREATE TABLE events (
  id INT64 NOT NULL,
  created_at TIMESTAMP
);
```

Handle defaults in application:
```go
err := queries.CreateEvent(ctx, db.CreateEventParams{
    ID:        generateID(),
    CreatedAt: time.Now(),
})
```

### Transactions

**PostgreSQL**:
- Full ACID transaction support
- BEGIN/COMMIT/ROLLBACK

**BigQuery**:
- Limited transaction support
- Primarily for DML within single statement
- Consider application-level transaction handling

### JSON Operations

**PostgreSQL** (JSONB operators):
```sql
SELECT * FROM events
WHERE data->>'status' = 'active';
```

**BigQuery** (JSON functions):
```sql
SELECT * FROM events
WHERE JSON_EXTRACT_SCALAR(data, '$.status') = 'active';
```

## Code Changes

### Generated Go Code Differences

Parameter types remain similar, but some changes:

**PostgreSQL generated code**:
```go
type CreateAuthorParams struct {
    Name string
    Bio  sql.NullString
}
```

**BigQuery generated code**:
```go
type CreateAuthorParams struct {
    ID   int64
    Name string
    Bio  string // or sql.NullString for nullable
}
```

**Notable Differences**:
- Must provide ID for BigQuery inserts
- Some null handling may differ

## Migration Checklist

- [ ] Update sqlc.yaml engine to "bigquery"
- [ ] Convert schema file:
  - [ ] SERIAL → INT64
  - [ ] TEXT → STRING
  - [ ] Array syntax (TEXT[] → ARRAY&lt;STRING&gt;)
  - [ ] JSONB → JSON
  - [ ] Remove PRIMARY KEY constraints
  - [ ] Remove FOREIGN KEY constraints
  - [ ] Remove DEFAULT clauses
- [ ] Update queries:
  - [ ] $1, $2... → @param_name
  - [ ] Remove RETURNING clauses
  - [ ] Convert ARRAY operators to UNNEST
  - [ ] Update JSON operations
- [ ] Update application code:
  - [ ] Implement ID generation
  - [ ] Handle default values
  - [ ] Adjust transaction logic
  - [ ] Test generated code

## Testing Your Migration

1. **Generate Code**: Run `sqlc generate` with BigQuery engine
2. **Compile**: Ensure generated Go code compiles
3. **Unit Tests**: Update tests for parameter changes
4. **Integration Tests**: Test against BigQuery emulator or instance

```bash
# Set BigQuery project for testing
export BIGQUERY_PROJECT_ID="your-test-project"

# Generate code
sqlc generate

# Run tests
go test ./...
```

## Common Issues and Solutions

### Issue: SERIAL Type Not Supported

**Error**: Unknown type SERIAL

**Solution**: Replace with INT64 and implement ID generation in application.

### Issue: RETURNING Clause Not Supported

**Error**: RETURNING clause syntax error

**Solution**: Remove RETURNING and generate IDs before INSERT.

### Issue: Array Syntax Errors

**Error**: Syntax error with TEXT[]

**Solution**: Use ARRAY&lt;STRING&gt; syntax.

### Issue: Primary Key Constraint Errors

**Error**: PRIMARY KEY not supported

**Solution**: Remove PRIMARY KEY from schema; enforce uniqueness in application.

## Performance Considerations

### BigQuery Characteristics

- **Columnar Storage**: Optimized for analytical queries
- **Partitioning**: Use table partitioning for large datasets
- **Clustering**: Cluster frequently filtered columns
- **Cost**: Queries charged by data scanned

### Migration Impact

- SELECT * is expensive in BigQuery (scans all columns)
- Consider specifying only needed columns
- Use partitioning/clustering for large tables

## Resources

- [BigQuery SQL Syntax](https://cloud.google.com/bigquery/docs/reference/standard-sql/)
- [PostgreSQL to BigQuery Migration Guide](https://cloud.google.com/architecture/dw2bq/postgresql/postgresql-bq-migration-overview)
- [sqlc BigQuery Documentation](../howto/bigquery.md)
- [BigQuery Best Practices](https://cloud.google.com/bigquery/docs/best-practices)

## Example Migration

See the complete examples in the sqlc repository:

- PostgreSQL: `examples/authors/postgresql/`
- BigQuery: `examples/authors/bigquery/`

Compare these examples to see the differences in practice.
