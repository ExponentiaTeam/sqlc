# BigQuery Configuration Examples

This document provides comprehensive examples of sqlc configuration files for BigQuery projects.

## Table of Contents

1. [Basic Configuration](#basic-configuration)
2. [Development Environment](#development-environment)
3. [Production Environment](#production-environment)
4. [Multi-Environment Setup](#multi-environment-setup)
5. [With Database Analysis](#with-database-analysis)
6. [Complete Example](#complete-example)

## Basic Configuration

The simplest BigQuery configuration for code generation only:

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

## Development Environment

Configuration optimized for local development with fast iteration:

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
      database: false  # Disable database analysis for faster generation
    gen:
      go:
        package: "db"
        out: "db"
        emit_json_tags: true
        emit_interface: true
        emit_empty_slices: true
        json_tags_case_style: "camel"
```

Required environment variables:
```bash
export BIGQUERY_DEV_PROJECT_ID="my-dev-project"
```

## Production Environment

Configuration with database validation enabled for production:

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
        emit_interface: true
        emit_exported_queries: true
```

Required environment variables:
```bash
export BIGQUERY_PROD_PROJECT_ID="my-prod-project"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
```

## Multi-Environment Setup

Managing multiple environments in a single configuration:

```yaml
version: "2"
sql:
  # Development environment
  - name: "dev"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_DEV_PROJECT}"
    analyzer:
      database: false
    gen:
      go:
        package: "db"
        out: "db/dev"
        emit_json_tags: true

  # Staging environment
  - name: "staging"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_STAGING_PROJECT}"
    analyzer:
      database: true
    rules:
      - sqlc/db-prepare
    gen:
      go:
        package: "db"
        out: "db/staging"
        emit_json_tags: true

  # Production environment
  - name: "prod"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROD_PROJECT}"
    analyzer:
      database: true
    rules:
      - sqlc/db-prepare
    gen:
      go:
        package: "db"
        out: "db/prod"
        emit_json_tags: true
```

Required environment variables:
```bash
export BIGQUERY_DEV_PROJECT="my-project-dev"
export BIGQUERY_STAGING_PROJECT="my-project-staging"
export BIGQUERY_PROD_PROJECT="my-project-prod"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
```

## With Database Analysis

Configuration for using `sqlc vet` with BigQuery database analysis:

```yaml
version: "2"
sql:
  - name: "myapp"
    schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
    analyzer:
      database: true  # Required for sqlc vet
    rules:
      - sqlc/db-prepare  # Built-in rule
      - no-full-table-scan  # Custom rule
    gen:
      go:
        package: "db"
        out: "db"

rules:
  - name: "no-full-table-scan"
    message: "Query may perform a full table scan"
    rule: |
      query.sql.contains("WHERE") == false
```

Run validation:
```bash
sqlc vet
```

## Complete Example

A comprehensive configuration with all features:

```yaml
version: "2"

# Cloud configuration (optional - for sqlc Cloud features)
cloud:
  project: "01HAQMMECEYQYKFJN8MP16QC41"

# SQL configurations
sql:
  - name: "main"
    # Schema and query paths
    schema:
      - "schema/tables.sql"
      - "schema/views.sql"
    queries:
      - "queries/authors.sql"
      - "queries/books.sql"

    # Engine configuration
    engine: "bigquery"

    # Database connection
    database:
      uri: "${BIGQUERY_PROJECT_ID}"

    # Query validation
    strict_function_checks: false  # BigQuery UDFs may not be detected
    strict_order_by: true

    # Analyzer configuration
    analyzer:
      database: true

    # Validation rules
    rules:
      - sqlc/db-prepare
      - no-select-star

    # Code generation
    gen:
      go:
        # Output configuration
        package: "db"
        out: "internal/db"

        # Struct generation
        emit_db_tags: true
        emit_json_tags: true
        emit_exact_table_names: false
        emit_empty_slices: true
        omit_unused_structs: false

        # Query generation
        emit_interface: true
        emit_exported_queries: true
        emit_params_struct_pointers: false
        emit_result_struct_pointers: false
        emit_methods_with_db_argument: false

        # Additional features
        emit_enum_valid_method: true
        emit_all_enum_values: true
        emit_sql_as_comment: true

        # Naming conventions
        json_tags_case_style: "camel"
        json_tags_id_uppercase: false
        initialisms: ["id", "url", "api"]

        # File naming
        output_db_file_name: "db.go"
        output_models_file_name: "models.go"
        output_querier_file_name: "querier.go"
        output_batch_file_name: "batch.go"

        # Build tags
        build_tags: "bigquery"

        # Parameter limits
        query_parameter_limit: 5

# Custom validation rules
rules:
  - name: "no-select-star"
    message: "SELECT * is not recommended. Specify columns explicitly."
    rule: |
      query.sql.contains("SELECT *")

# Global overrides (optional)
overrides:
  go:
    # Global type overrides for BigQuery types
    overrides:
      - db_type: "TIMESTAMP"
        engine: "bigquery"
        go_type:
          import: "time"
          type: "Time"
      - db_type: "JSON"
        engine: "bigquery"
        go_type:
          import: "encoding/json"
          type: "RawMessage"
```

Required environment variables:
```bash
export BIGQUERY_PROJECT_ID="my-project-id"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
```

## Authentication Methods

### 1. Application Default Credentials

The recommended approach for most use cases:

```bash
# For local development with your user account
gcloud auth application-default login

# For production with service account
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/key.json"
```

### 2. Service Account Key File

Create a service account in Google Cloud Console and download the JSON key:

```bash
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account-key.json"
export BIGQUERY_PROJECT_ID="my-project-id"
```

### 3. Workload Identity (GKE)

For applications running in Google Kubernetes Engine:

```yaml
# No explicit credentials needed in configuration
# Workload Identity handles authentication automatically
version: "2"
sql:
  - engine: "bigquery"
    database:
      uri: "my-project-id"
```

## Usage Examples

### Generate Code

```bash
sqlc generate
```

### Validate Queries

```bash
sqlc vet
```

### Compile and Check

```bash
sqlc compile
```

### Verify Configuration

```bash
sqlc verify
```

## Best Practices

1. **Use environment variables** for project IDs and credentials
2. **Disable database analysis** in development for faster iteration
3. **Enable database analysis** in CI/CD for validation
4. **Use custom rules** to enforce team standards
5. **Separate environments** using different configurations or environment variables
6. **Document required permissions** in your project README
7. **Use service accounts** with minimal required permissions in production
8. **Version control** your configuration but NOT credentials

## Required BigQuery Permissions

For `sqlc vet` to work with BigQuery, your service account needs:

- `bigquery.jobs.create` - To run validation queries
- `bigquery.datasets.get` - To access dataset metadata
- `bigquery.tables.get` - To access table schemas
- `bigquery.tables.list` - To list tables in datasets

## Troubleshooting

### "Permission denied" errors

Ensure your service account has the required permissions listed above.

### "Project not found" errors

Verify that `BIGQUERY_PROJECT_ID` is set correctly and the project exists.

### "Could not load credentials" errors

Check that `GOOGLE_APPLICATION_CREDENTIALS` points to a valid JSON key file.

### Slow generation times

Disable database analysis for faster local development:

```yaml
analyzer:
  database: false
```

## See Also

- [BigQuery Guide](./bigquery.md)
- [Configuration Reference](../reference/config.md)
- [Environment Variables](../reference/environment-variables.md)
