# Using sqlc with BigQuery

## Overview

sqlc supports generating type-safe Go code from BigQuery SQL queries using GoogleSQL syntax. BigQuery is Google Cloud's serverless data warehouse that enables scalable analysis over petabytes of data.

> **⚠️ EXPERIMENTAL STATUS**: BigQuery support is currently experimental and in active development.
>
> **Known Limitations**:
> - GoogleSQL parser implementation is incomplete - complex syntax may not work
> - STRUCT types have limited support
> - First build requires 3+ minutes due to C++ compilation (go-zetasql dependency)
> - Some advanced BigQuery features are not yet supported
>
> See the [Limitations](#limitations) section for full details.

## Quick Start

**TL;DR - Get started in 3 steps:**

```bash
# 1. Create schema.sql
cat > schema.sql << 'EOF'
CREATE TABLE authors (
  id INT64 NOT NULL,
  name STRING NOT NULL
);
EOF

# 2. Create query.sql
cat > query.sql << 'EOF'
-- name: GetAuthor :one
SELECT * FROM authors WHERE id = @id;

-- name: ListAuthors :many
SELECT * FROM authors ORDER BY name;
EOF

# 3. Create sqlc.yaml and generate
cat > sqlc.yaml << 'EOF'
version: "2"
sql:
  - schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    gen:
      go:
        package: "db"
        out: "db"
EOF

sqlc generate
```

**Generated code usage:**

```go
package main

import (
    "context"
    "database/sql"
    "fmt"

    "your-module/db"
    _ "github.com/googleapis/go-sql-spanner"
)

func main() {
    ctx := context.Background()
    conn, _ := sql.Open("bigquery", "bigquery://project-id/dataset")
    queries := db.New(conn)

    // Query an author
    author, _ := queries.GetAuthor(ctx, 1)
    fmt.Printf("Author: %s\n", author.Name)

    // List all authors
    authors, _ := queries.ListAuthors(ctx)
    for _, a := range authors {
        fmt.Printf("- %s\n", a.Name)
    }
}
```

**Key syntax differences from PostgreSQL:**

| PostgreSQL | BigQuery |
|-----------|----------|
| `$1, $2, ...` | `@param_name` |
| `TEXT` | `STRING` |
| `SERIAL` | `INT64` (generate IDs in app) |
| `TEXT[]` | `ARRAY<STRING>` |
| `RETURNING id` | Not supported - use `:exec` |
| `INTEGER` | `INT64` |

For complete examples, see [examples/](../../examples/).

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

## Troubleshooting

### Common Issues and Solutions

#### Build takes 3+ minutes on first run

**Issue**: First `sqlc generate` or `go build` takes a very long time.

**Cause**: The BigQuery engine uses [go-zetasql](https://github.com/goccy/go-zetasql) which includes C++ dependencies that must be compiled via CGO on first build.

**Solution**: This is expected behavior. Subsequent builds use Go's build cache and complete much faster (seconds). If you need to rebuild from scratch:
```bash
# Clear Go build cache if needed
go clean -cache
```

**CI/CD**: Cache the Go build directory to avoid recompiling on every CI run.

#### "Unknown engine: bigquery"

**Issue**: Error message indicates BigQuery engine is not recognized.

**Cause**: Using an older version of sqlc that doesn't include BigQuery support.

**Solution**:
```bash
# Check sqlc version
sqlc version

# Update to latest version
# See https://docs.sqlc.dev/en/latest/overview/install.html
```

#### Parser errors with valid BigQuery SQL

**Issue**: sqlc reports syntax errors on SQL that works in BigQuery.

**Cause**: The GoogleSQL parser is still in development. Complex syntax may not be fully supported.

**Solution**:
1. Simplify the query if possible
2. Check [BigQuery Syntax Support](../reference/bigquery-syntax.md) for known limitations
3. Report the issue on [sqlc GitHub](https://github.com/sqlc-dev/sqlc/issues) with a minimal reproduction

#### STRUCT types not generating correctly

**Issue**: Queries using STRUCT types fail to generate or generate incorrect Go types.

**Cause**: STRUCT type support is incomplete in the current implementation.

**Solution**:
- Use simpler types where possible
- Consider using JSON type as a workaround for complex nested data
- This is a known limitation tracked for future improvement

#### "Permission denied" errors during `sqlc vet`

**Issue**: Cannot validate queries against BigQuery database.

**Cause**: Service account lacks required BigQuery permissions.

**Solution**:
```bash
# Ensure service account has these permissions:
# - bigquery.jobs.create
# - bigquery.datasets.get
# - bigquery.tables.get
# - bigquery.tables.list

# Verify credentials are set
echo $GOOGLE_APPLICATION_CREDENTIALS

# Test authentication
gcloud auth application-default print-access-token
```

#### "Project not found" errors

**Issue**: Cannot connect to BigQuery project.

**Cause**: Project ID not set or incorrect.

**Solution**:
```bash
# Set project ID
export BIGQUERY_PROJECT_ID="your-actual-project-id"

# Verify in config
cat sqlc.yaml | grep uri

# List available projects
gcloud projects list
```

#### Generated code doesn't compile

**Issue**: `go build` fails on generated code.

**Cause**: Various issues including missing imports, type mismatches, or incompatible query syntax.

**Solution**:
1. Check generated code in `db/` directory
2. Look for type mismatches in query parameters
3. Ensure all required imports are available
4. Verify query annotations (`:one`, `:many`, `:exec`) are correct
5. Check that parameter names match between SQL and usage

**Example**:
```sql
-- Ensure parameter names are valid Go identifiers
-- Bad: @book-id (hyphen not allowed)
-- Good: @book_id (underscore okay)
SELECT * FROM books WHERE id = @book_id;
```

#### ARRAY parameters not working

**Issue**: Queries with ARRAY parameters fail.

**Cause**: ARRAY parameter passing requires proper syntax.

**Solution**:
```sql
-- Correct: Use UNNEST for array queries
SELECT * FROM books
WHERE EXISTS(
  SELECT 1 FROM UNNEST(tags) AS tag
  WHERE tag IN UNNEST(@tag_list)
);

-- In Go, pass []string for @tag_list
books, err := queries.BooksByTags(ctx, []string{"fiction", "adventure"})
```

#### Authentication fails in production

**Issue**: Works locally but fails in production environment.

**Cause**: Missing or incorrect credentials configuration.

**Solution**:
```bash
# For local development
gcloud auth application-default login

# For production (Kubernetes/GKE)
# Use Workload Identity - no explicit credentials needed

# For production (other)
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"

# Verify credentials
gcloud auth application-default print-access-token
```

#### Slow `sqlc generate` performance

**Issue**: Code generation takes a long time.

**Cause**: Database analysis is enabled and querying BigQuery.

**Solution**:
```yaml
# Disable database analysis for faster local development
version: "2"
sql:
  - engine: "bigquery"
    analyzer:
      database: false  # Add this
    gen:
      go:
        package: "db"
        out: "db"
```

Enable `analyzer.database: true` only in CI/CD for validation.

### Getting Help

If you encounter issues not covered here:

1. Check the [BigQuery Syntax Support](../reference/bigquery-syntax.md) documentation
2. Review the [Configuration Examples](./bigquery-config-examples.md)
3. Search [sqlc GitHub Issues](https://github.com/sqlc-dev/sqlc/issues)
4. Ask in the [sqlc Discord](https://discord.gg/EcXzGe5SEs)
5. File a new issue with:
   - sqlc version (`sqlc version`)
   - Minimal reproduction (sqlc.yaml, schema.sql, query.sql)
   - Error message or unexpected behavior
   - Expected vs actual output

## Next Steps

- Review the [BigQuery Configuration Examples](./bigquery-config-examples.md) for comprehensive configuration patterns
- Review the [GoogleSQL reference documentation](https://cloud.google.com/bigquery/docs/reference/standard-sql/)
- Explore the [BigQuery examples](../../examples/)
- Check the [Configuration Reference](../reference/config.md) for all available options
- Review [Environment Variables](../reference/environment-variables.md) for BigQuery-specific variables
