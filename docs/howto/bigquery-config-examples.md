# BigQuery Configuration Examples

This document provides comprehensive examples of sqlc configuration files for BigQuery projects.

## Table of Contents

1. [Basic Configuration](#basic-configuration)
2. [Development Environment](#development-environment)
3. [Production Environment](#production-environment)
4. [Multi-Environment Setup](#multi-environment-setup)
5. [With Database Analysis](#with-database-analysis)
6. [Complete Example](#complete-example)
7. [Authentication Methods](#authentication-methods)
8. [Testing Configuration](#testing-configuration)
9. [CI/CD Configuration](#ci-cd-configuration)
10. [Monorepo Configuration](#monorepo-configuration)
11. [Advanced Authentication Patterns](#advanced-authentication-patterns)
12. [Usage Examples](#usage-examples)
13. [Best Practices](#best-practices)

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

## Testing Configuration

### Unit Testing Setup

Configuration for testing without real BigQuery connections:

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
        emit_json_tags: true
        emit_interface: true  # Enable for easier mocking in tests
        emit_empty_slices: true
```

### Integration Testing

Configuration for integration tests with BigQuery emulator or test project:

```yaml
version: "2"
sql:
  - name: "test"
    schema: "testdata/schema.sql"
    queries: "testdata/query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_TEST_PROJECT_ID}"
    analyzer:
      database: true  # Validate against test database
    gen:
      go:
        package: "dbtest"
        out: "internal/db/test"
        emit_json_tags: true
        emit_interface: true
```

Test setup:
```bash
export BIGQUERY_TEST_PROJECT_ID="test-project"
export GOOGLE_APPLICATION_CREDENTIALS="./test-credentials.json"
sqlc generate
```

## CI/CD Configuration

### GitHub Actions

Configuration for GitHub Actions workflow:

**sqlc.yaml:**
```yaml
version: "2"
sql:
  - schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
    analyzer:
      database: true  # Enable validation in CI
    rules:
      - sqlc/db-prepare
    strict_function_checks: true
    gen:
      go:
        package: "db"
        out: "db"
        emit_json_tags: true
```

**.github/workflows/sqlc.yml:**
```yaml
name: Generate and Validate sqlc

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  sqlc:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Setup Google Cloud Auth
        uses: google-github-actions/auth@v1
        with:
          credentials_json: ${{ secrets.GCP_CREDENTIALS }}

      - name: Install sqlc
        run: |
          curl -L https://downloads.sqlc.dev/sqlc_1.x.x_linux_amd64.tar.gz | tar xz
          sudo mv sqlc /usr/local/bin/

      - name: Generate sqlc code
        env:
          BIGQUERY_PROJECT_ID: ${{ secrets.BIGQUERY_PROJECT_ID }}
        run: sqlc generate

      - name: Verify no uncommitted changes
        run: |
          git diff --exit-code db/

      - name: Build generated code
        run: go build ./...

      - name: Run tests
        run: go test ./...
```

### GitLab CI

Configuration for GitLab CI/CD:

**sqlc.yaml:**
```yaml
version: "2"
sql:
  - schema: "schema.sql"
    queries: "query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
    analyzer:
      database: true
    rules:
      - sqlc/db-prepare
    gen:
      go:
        package: "db"
        out: "db"
```

**.gitlab-ci.yml:**
```yaml
image: golang:1.21

stages:
  - generate
  - test

variables:
  BIGQUERY_PROJECT_ID: $BIGQUERY_PROJECT_ID

before_script:
  - curl -L https://downloads.sqlc.dev/sqlc_1.x.x_linux_amd64.tar.gz | tar xz
  - mv sqlc /usr/local/bin/
  - echo $GCP_CREDENTIALS > /tmp/credentials.json
  - export GOOGLE_APPLICATION_CREDENTIALS=/tmp/credentials.json

sqlc-generate:
  stage: generate
  script:
    - sqlc generate
    - go build ./...
  artifacts:
    paths:
      - db/
    expire_in: 1 hour

test:
  stage: test
  dependencies:
    - sqlc-generate
  script:
    - go test -v ./...
```

### Docker Build

Configuration for containerized builds:

**sqlc.yaml:**
```yaml
version: "2"
sql:
  - schema: "/app/schema.sql"
    queries: "/app/query.sql"
    engine: "bigquery"
    database:
      uri: "${BIGQUERY_PROJECT_ID}"
    gen:
      go:
        package: "db"
        out: "/app/db"
        emit_json_tags: true
```

**Dockerfile:**
```dockerfile
FROM golang:1.21 AS builder

# Install sqlc
RUN curl -L https://downloads.sqlc.dev/sqlc_1.x.x_linux_amd64.tar.gz | tar xz && \
    mv sqlc /usr/local/bin/

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Generate sqlc code
ARG BIGQUERY_PROJECT_ID
ENV BIGQUERY_PROJECT_ID=${BIGQUERY_PROJECT_ID}
RUN sqlc generate

# Build application
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Runtime image
FROM gcr.io/distroless/base-debian11
COPY --from=builder /app/main /
CMD ["/main"]
```

**Build command:**
```bash
docker build --build-arg BIGQUERY_PROJECT_ID=my-project -t myapp .
```

## Monorepo Configuration

### Multiple Services

Configuration for monorepo with multiple services:

```yaml
version: "2"
sql:
  # User Service
  - name: "users"
    schema: "services/users/schema/*.sql"
    queries: "services/users/queries/*.sql"
    engine: "bigquery"
    database:
      uri: "bigquery://${BIGQUERY_PROJECT_ID}/users_dataset"
    gen:
      go:
        package: "usersdb"
        out: "services/users/internal/db"
        emit_json_tags: true
        json_tags_case_style: "camel"

  # Orders Service
  - name: "orders"
    schema: "services/orders/schema/*.sql"
    queries: "services/orders/queries/*.sql"
    engine: "bigquery"
    database:
      uri: "bigquery://${BIGQUERY_PROJECT_ID}/orders_dataset"
    gen:
      go:
        package: "ordersdb"
        out: "services/orders/internal/db"
        emit_json_tags: true
        json_tags_case_style: "camel"

  # Analytics Service
  - name: "analytics"
    schema: "services/analytics/schema/*.sql"
    queries: "services/analytics/queries/*.sql"
    engine: "bigquery"
    database:
      uri: "bigquery://${BIGQUERY_PROJECT_ID}/analytics_dataset"
    gen:
      go:
        package: "analyticsdb"
        out: "services/analytics/internal/db"
        emit_json_tags: true
        json_tags_case_style: "camel"
```

### Shared Types

Configuration with shared types across services:

```yaml
version: "2"
sql:
  # Shared types
  - name: "shared"
    schema: "shared/schema/*.sql"
    queries: "shared/queries/*.sql"
    engine: "bigquery"
    gen:
      go:
        package: "shared"
        out: "pkg/db/shared"
        emit_json_tags: true

  # Service using shared types
  - name: "service1"
    schema:
      - "shared/schema/*.sql"
      - "services/service1/schema/*.sql"
    queries: "services/service1/queries/*.sql"
    engine: "bigquery"
    gen:
      go:
        package: "service1db"
        out: "services/service1/internal/db"
        emit_json_tags: true
```

## Advanced Authentication Patterns

### Multiple Service Accounts

Use different service accounts for different environments:

```yaml
version: "2"
sql:
  - name: "production"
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

**Environment setup:**
```bash
# Development
export GOOGLE_APPLICATION_CREDENTIALS="./credentials/dev-sa.json"
export BIGQUERY_PROJECT_ID="dev-project"

# Production
export GOOGLE_APPLICATION_CREDENTIALS="./credentials/prod-sa.json"
export BIGQUERY_PROJECT_ID="prod-project"
```

### Credential Rotation

Configuration supporting credential rotation:

```bash
#!/bin/bash
# rotate-credentials.sh

# Fetch new credentials from secret manager
gcloud secrets versions access latest --secret="sqlc-bigquery-sa" > /tmp/new-credentials.json

# Update environment
export GOOGLE_APPLICATION_CREDENTIALS="/tmp/new-credentials.json"
export BIGQUERY_PROJECT_ID="my-project"

# Generate code
sqlc generate

# Clean up
rm /tmp/new-credentials.json
```

### Cross-Project Access

Configuration for accessing multiple BigQuery projects:

```yaml
version: "2"
sql:
  # Primary project
  - name: "primary"
    schema: "schema/primary/*.sql"
    queries: "queries/primary/*.sql"
    engine: "bigquery"
    database:
      uri: "bigquery://primary-project-id/primary_dataset"
    gen:
      go:
        package: "primarydb"
        out: "db/primary"

  # Analytics project
  - name: "analytics"
    schema: "schema/analytics/*.sql"
    queries: "queries/analytics/*.sql"
    engine: "bigquery"
    database:
      uri: "bigquery://analytics-project-id/analytics_dataset"
    gen:
      go:
        package: "analyticsdb"
        out: "db/analytics"
```

Service account needs permissions in both projects.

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

### Generate for Specific Configuration

```bash
# Using custom config file
sqlc -f sqlc.prod.yaml generate

# Using environment selection
ENV=production sqlc generate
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
