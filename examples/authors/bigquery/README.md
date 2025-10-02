# BigQuery Authors Example

This example demonstrates basic CRUD operations with sqlc and BigQuery (GoogleSQL).

## Configuration

The BigQuery configuration is in `../sqlc.yaml`:

```yaml
- name: bigquery
  schema: bigquery/schema.sql
  queries: bigquery/query.sql
  engine: bigquery
  database:
    uri: "${BIGQUERY_PROJECT_ID}"
  gen:
    go:
      package: authors
      out: bigquery
      emit_prepared_queries: false
```

### Key Configuration Options

- **engine**: `bigquery` - Specifies GoogleSQL syntax
- **database.uri**: Project ID for BigQuery connection (used for `sqlc vet`)
- **emit_prepared_queries**: `false` - BigQuery doesn't use prepared statements

## Authentication

Set up authentication using one of these methods:

### Option 1: Application Default Credentials (Recommended)

```bash
gcloud auth application-default login
```

### Option 2: Service Account Key

```bash
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
```

## Environment Variables

```bash
export BIGQUERY_PROJECT_ID="your-project-id"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/credentials.json"  # Optional
```

## Generate Code

From the `examples/authors` directory:

```bash
sqlc generate
```

This will generate type-safe Go code in the `bigquery/` directory.

## Schema

The schema (`schema.sql`) defines a simple authors table:

```sql
CREATE TABLE authors (
  id   INT64 NOT NULL,
  name STRING NOT NULL,
  bio  STRING
);
```

## Queries

The queries (`query.sql`) include:

- `GetAuthor` - Fetch a single author by ID
- `ListAuthors` - List all authors
- `CreateAuthor` - Insert a new author
- `DeleteAuthor` - Delete an author by ID

## BigQuery Data Types

| BigQuery Type | Go Type |
|--------------|---------|
| INT64        | int64   |
| STRING       | string  |

## Notes

- BigQuery uses `@param` syntax for named parameters
- BigQuery doesn't support `RETURNING` clause
- Use `LIMIT 1` instead of PostgreSQL's `:one` for single row queries

## See Also

- [BigQuery Guide](../../../docs/howto/bigquery.md)
- [BigQuery Configuration Examples](../../../docs/howto/bigquery-config-examples.md)
- [GoogleSQL Reference](https://cloud.google.com/bigquery/docs/reference/standard-sql/)
