# Using sqlc with BigQuery

## Overview

sqlc supports generating type-safe Go code from BigQuery SQL queries using GoogleSQL syntax. BigQuery is Google Cloud's serverless data warehouse that enables scalable analysis over petabytes of data.

**Status**: BigQuery support is currently experimental and in active development.

## Getting Started

### Prerequisites

- sqlc installed (version 1.x or later)
- A BigQuery project (for testing against real database)
- Familiarity with GoogleSQL syntax
- Google Cloud credentials configured (see [Authentication](#authentication) section)

### Project Setup

Create a `sqlc.yaml` configuration file in your project root:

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

## Configuration

### Basic Configuration

The minimal BigQuery configuration requires only the engine specification:

```yaml
version: "2"
sql:
  - name: "mydb"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    gen:
      go:
        package: "db"
        out: "db"
```

### Database Connection Configuration

BigQuery connections can be configured using the `database` section:

```yaml
version: "2"
sql:
  - name: "mydb"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
    gen:
      go:
        package: "db"
        out: "db"
```

#### URI Format

BigQuery database URIs can take several forms:

1. **Project ID only** (most common for code generation):
   ```yaml
   database:
     uri: "my-project-id"
   ```
   or using environment variables:
   ```yaml
   database:
     uri: "${BIGQUERY_PROJECT_ID}"
   ```

2. **Project and Dataset**:
   ```yaml
   database:
     uri: "bigquery://my-project-id/my_dataset"
   ```

3. **Full format with location**:
   ```yaml
   database:
     uri: "bigquery://my-project-id/my_dataset?location=US"
   ```

**Note**: For `sqlc generate` (code generation only), you typically don't need a database URI. The `database` configuration is primarily used for `sqlc vet` and database analysis features.

## Authentication

sqlc supports multiple authentication methods for BigQuery when using features that require database access (like `sqlc vet`):

### 1. Application Default Credentials (ADC)

The recommended method. No explicit configuration needed if you're already authenticated:

```bash
# Authenticate with your Google account
gcloud auth application-default login

# Or use a service account
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account-key.json"
```

Configuration:
```yaml
version: "2"
sql:
  - engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
    # No credentials specified - uses ADC
```

### 2. Service Account Key File

Specify a service account JSON key file via environment variable:

```bash
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
export BIGQUERY_PROJECT_ID="my-project-id"
```

Configuration:
```yaml
version: "2"
sql:
  - engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
```

### 3. Environment Variable Configuration

You can use environment variables in your configuration:

```yaml
version: "2"
sql:
  - engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
```

Then set:
```bash
export BIGQUERY_PROJECT_ID="my-project-id"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/credentials.json"
```

### Authentication for sqlc vet

When using `sqlc vet` to analyze queries against a real BigQuery database:

```yaml
version: "2"
sql:
  - schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
    analyzer:
      database: true  # Enable database analysis
    rules:
      - sqlc/db-prepare
```

Ensure your credentials have appropriate permissions:
- `bigquery.jobs.create` - To run queries
- `bigquery.datasets.get` - To access dataset metadata
- `bigquery.tables.get` - To access table schemas
- `bigquery.tables.list` - To list tables

### Configuration Examples

#### Development Environment

```yaml
version: "2"
sql:
  - name: "development"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_DEV_PROJECT_ID}"
    analyzer:
      database: false  # Disable for faster local development
    gen:
      go:
        package: "db"
        out: "db"
        emit_json_tags: true
```

#### Production Configuration

```yaml
version: "2"
sql:
  - name: "production"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROD_PROJECT_ID}"
    analyzer:
      database: true  # Enable database validation
    rules:
      - sqlc/db-prepare
    gen:
      go:
        package: "db"
        out: "db"
        emit_prepared_queries: false  # BigQuery doesn't use prepared statements
        emit_json_tags: true
```

#### Multi-Environment Setup

```yaml
version: "2"
sql:
  - name: "dev-bigquery"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_DEV_PROJECT}"
    gen:
      go:
        package: "db"
        out: "db/dev"
  - name: "prod-bigquery"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROD_PROJECT}"
    gen:
      go:
        package: "db"
        out: "db/prod"
```

### Schema Definition

Create your schema using GoogleSQL DDL syntax (`schema.sql`):

```sql
CREATE TABLE authors (
  id   INT64 NOT NULL,
  name STRING NOT NULL,
  bio  STRING
);
```

### Query Definition

Write your queries using GoogleSQL syntax and sqlc annotations (`query.sql`):

```sql
-- name: GetAuthor :one
SELECT * FROM authors
WHERE id = @id LIMIT 1;

-- name: ListAuthors :many
SELECT * FROM authors
ORDER BY name;

-- name: CreateAuthor :exec
INSERT INTO authors (id, name, bio)
VALUES (@id, @name, @bio);

-- name: DeleteAuthor :exec
DELETE FROM authors
WHERE id = @id;
```

### Generate Code

Run sqlc to generate type-safe Go code:

```bash
sqlc generate
```

This will create Go code in the `db` directory with type-safe functions for each query.

## BigQuery Data Types

sqlc supports the following BigQuery data types:

| BigQuery Type | Go Type |
|--------------|---------|
| INT64 | int64 |
| FLOAT64 | float64 |
| NUMERIC | string |
| BIGNUMERIC | string |
| STRING | string |
| BYTES | []byte |
| BOOL | bool |
| DATE | time.Time |
| DATETIME | time.Time |
| TIME | time.Time |
| TIMESTAMP | time.Time |
| ARRAY<T> | []T (basic types) |
| GEOGRAPHY | string |
| JSON | string |

**Note**: STRUCT types are not yet fully supported.

## Parameters

BigQuery uses named parameters with the `@` prefix:

```sql
-- name: GetBooksByYear :many
SELECT * FROM books
WHERE year = @year AND author_id = @author_id;
```

You can also use the `sqlc.arg()` function:

```sql
-- name: GetBook :one
SELECT * FROM books
WHERE book_id = sqlc.arg(book_id);
```

## Working with ARRAY Types

BigQuery's ARRAY type is commonly used for storing repeated values:

### Schema with ARRAY

```sql
CREATE TABLE books (
  book_id INT64 NOT NULL,
  title STRING NOT NULL,
  tags ARRAY<STRING> NOT NULL
);
```

### Querying with ARRAY

Use UNNEST to query array elements:

```sql
-- name: BooksByTags :many
SELECT book_id, title, tags
FROM books
WHERE EXISTS(
  SELECT 1 FROM UNNEST(tags) AS tag
  WHERE tag IN UNNEST(@tags)
);
```

### Inserting ARRAY Values

```sql
-- name: CreateBook :exec
INSERT INTO books (book_id, title, tags)
VALUES (@book_id, @title, @tags);
```

In Go, arrays are represented as slices:

```go
// Generated Go code will accept []string for tags parameter
err := queries.CreateBook(ctx, db.CreateBookParams{
    BookID: 1,
    Title:  "My Book",
    Tags:   []string{"fiction", "adventure"},
})
```

## Batch Operations

sqlc supports batch operations for BigQuery:

### :batchexec

Execute multiple statements efficiently:

```sql
-- name: CreateBooks :batchexec
INSERT INTO books (book_id, title, author_id)
VALUES (@book_id, @title, @author_id);
```

### :batchmany

Query with multiple parameter sets:

```sql
-- name: BooksByYear :batchmany
SELECT * FROM books
WHERE year = @year;
```

### :execresult

Get execution result information:

```sql
-- name: DeleteBook :execresult
DELETE FROM books
WHERE book_id = @book_id;
```

## Limitations

The BigQuery engine is experimental and has the following known limitations:

1. **Parser**: The GoogleSQL parser is not yet fully implemented. Basic queries work, but complex syntax may not be supported.
2. **STRUCT Types**: STRUCT types are not yet fully supported for code generation.
3. **RETURNING Clause**: BigQuery does not support the RETURNING clause (unlike PostgreSQL).
4. **Complex Types**: Nested ARRAY and STRUCT types have limited support.

## Examples

Complete examples are available in the sqlc repository:

- `examples/authors/bigquery/` - Simple CRUD operations
- `examples/booktest/bigquery/` - ARRAY types, JOINs, and UNNEST
- `examples/ondeck/bigquery/` - Multi-table schema with migrations
- `examples/batch/bigquery/` - Batch operations

## Testing

For local development and testing, you can use the BigQuery emulator or test against a real BigQuery project.

Set the project ID environment variable for tests:

```bash
export BIGQUERY_PROJECT_ID="your-project-id"
```

## Next Steps

- Review the [BigQuery Configuration Examples](./bigquery-config-examples.md) for comprehensive configuration patterns
- Review the [GoogleSQL reference documentation](https://cloud.google.com/bigquery/docs/reference/standard-sql/)
- Explore the [BigQuery examples](../../examples/)
- Check the [Configuration Reference](../reference/config.md) for all available options
- Review [Environment Variables](../reference/environment-variables.md) for BigQuery-specific variables
