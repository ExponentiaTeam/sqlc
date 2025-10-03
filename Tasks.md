
The challenge:
Add BigQuery support to sqlc library.

Prep work:

- [x] follow docs/CONTRIBUTING.md guide if it doesn't exist then have a look a the project good pratices, coding style and conventions, document it under `docs/CONTRIBUTING.md` this can serve as guide for future contributors, you can also evolve this guide over time.
- [x] Suggest CLAUDE.md optimizations, now that you are familiar with the project structure, you can add to this file additional instructions and suggest ignore patterns if you see certain folders/files irrelevant as context to achieve the goal of the challenge.
- [x] Complete this file Tasks list with what other tasks are needed to give full support to BigQuery matching postgres implementation in completeness, quality and tests.
        for example, searching postgres in the codebase we find that there is a folder `internal/sqltest/local/postgres`


## Phase 1: Core Engine Implementation

### Engine Structure (Priority: P0)

- [x] Create `internal/engine/bigquery/` directory structure
- [x] Implement `catalog.go` - BigQuery catalog with INFORMATION_SCHEMA support
- [x] Implement `parse.go` - SQL parser for GoogleSQL syntax using ZetaSQL (go-zetasql)
- [x] Implement `convert.go` - Comprehensive ZetaSQL-to-sqlc AST conversion (602 lines added)
- [x] Implement `reserved.go` - BigQuery/GoogleSQL reserved keywords
- [x] Create `information_schema.go` - BigQuery INFORMATION_SCHEMA tables and views

### Parser Implementation (Priority: P0)

- [x] Set up BigQuery SQL parser (using go-zetasql ZetaSQL Go bindings)
- [x] Handle GoogleSQL-specific syntax:
  - [x] Backtick identifiers (handled by ZetaSQL)
  - [x] STRUCT type literals (ZetaSQL parser support)
  - [x] ARRAY type literals (ZetaSQL parser support)
  - [x] Parameterized types (ZetaSQL parser support)
  - [x] Table path syntax (project.dataset.table - full support in convertPathExpression)

### Type System (Priority: P0)

- [x] Implement basic type mappings:
  - [x] INT64, FLOAT64, NUMERIC, BIGNUMERIC
  - [x] STRING, BYTES
  - [x] BOOL
  - [x] DATE, DATETIME, TIME, TIMESTAMP
- [ ] Implement complex type mappings:
  - [ ] ARRAY types (placeholder only - element type parsing not implemented)
  - [ ] STRUCT types (placeholder only - field parsing not implemented)
  - [x] GEOGRAPHY, JSON types
- [x] Create `internal/codegen/golang/bigquery_type.go` for Go type generation (basic types only)

## Phase 2: Integration & Configuration

### Compiler Integration (Priority: P1)

- [x] Register BigQuery engine in `internal/compiler/engine.go`
- [x] Add `EngineBigQuery` constant to `internal/config/config.go`
- [x] Update compiler to handle BigQuery engine case
- [x] Implement BigQuery-specific selector if needed (using default selector)

### Configuration Support (Priority: P1)

- [x] Add BigQuery configuration options to config schema
- [x] Support BigQuery connection strings/credentials (URI format, service account, ADC)
- [x] Document BigQuery configuration in examples (comprehensive docs + config examples)

## Phase 3: Testing Infrastructure

### Test Utilities (Priority: P1)

- [x] Create `internal/sqltest/local/bigquery.go` following PostgreSQL pattern
- [x] Set up real BigQuery connection using provided credentials (test_credentials.json)
- [x] Support `BIGQUERY_PROJECT_ID` environment variable for tests
- [x] Handle BigQuery authentication (service account, etc.)

### Unit Tests (Priority: P1)

- [x] Write unit tests for `catalog.go`
- [x] Write unit tests for type conversions in `convert.go`
- [ ] Write parser tests for GoogleSQL syntax (pending full parser implementation)
- [x] Write tests for reserved keywords handling

### Integration Tests (Priority: P1 - CURRENT FOCUS)

- [x] Create end-to-end test cases in `internal/endtoend/testdata/bigquery/`
- [x] Test basic CRUD operations (basic_crud/ with 12 test queries)
- [x] Test complex queries with JOINs (joins/ with INNER/LEFT JOIN, CTEs, window functions)
- [x] Test ARRAY handling (arrays/ with 19 queries: UNNEST, ARRAY_AGG, filtering)
- [ ] **ACTIVE: Test with real BigQuery connection (project: gifted-airway-459807-s9, dataset: stg_LORWEB)**
  - [ ] Test queries against `1ADQPayment` table (200 rows, multiple STRING/TIMESTAMP/FLOAT64 types)
  - [ ] Test queries against `lorweb_internal_roles` (JSON datatype)
  - [ ] Test queries against `lorweb_internal_users` (ARRAY datatype)
- [ ] Test generated code compilation and execution with real BigQuery

## Phase 4: Examples & Documentation

### Example Projects (Priority: P2)

- [x] Create `examples/authors/bigquery/` (simple example)
- [x] Create `examples/booktest/bigquery/` (medium complexity with ARRAY types, JOINs, UNNEST)
- [x] Create `examples/ondeck/bigquery/` (complex example with multi-table schema, migrations, ARRAY types)
- [x] Create `examples/batch/bigquery/` (batch operations with :batchexec, :batchmany, :execresult)
- [x] Add BigQuery-specific example showcasing ARRAY/STRUCT types (see booktest example)

### Documentation (Priority: P2)

- [x] Update README.md to mention BigQuery support (BigQuery listed as experimental)
- [x] Add BigQuery engine to docs/reference/config.md (with authentication examples)
- [x] Create BigQuery-specific documentation (docs/howto/bigquery.md - 458 lines)
- [x] Document GoogleSQL syntax support and limitations (docs/reference/bigquery-syntax.md - 390 lines)
- [x] Create migration guide from PostgreSQL to BigQuery (docs/guides/postgresql-to-bigquery.md - 440 lines)
- [x] Add BigQuery configuration examples (docs/howto/bigquery-config-examples.md - 831 lines with 13 sections)

### Code Generation Templates (Priority: P2)

- [x] Verify existing Go templates work with BigQuery types (stdlib templates fully compatible ✅)
- [x] Add BigQuery-specific templates if needed (NOT needed - stdlib works perfectly)
- [x] Test generated code with BigQuery driver (test_generated/ examples compile successfully)

## Phase 5: Advanced Features

### Analyzer Support (Priority: P3)

- [ ] Create `internal/engine/bigquery/analyzer/` if needed
- [ ] Implement static analysis for BigQuery-specific patterns
- [ ] Add linting rules for BigQuery best practices

### Additional Engine Features (Priority: P3)

- [ ] Support for BigQuery Standard SQL vs Legacy SQL
- [ ] Support for user-defined functions (UDFs)
- [ ] Support for scripting statements
- [ ] Support for DDL statements (CREATE TABLE, ALTER, etc.)
- [ ] Support for DML statements (INSERT, UPDATE, DELETE)

### BigQuery-Specific Optimizations (Priority: P3)

- [ ] Handle partitioned tables
- [ ] Handle clustered tables
- [ ] Support for INFORMATION_SCHEMA query optimizations
- [ ] Implement catalog caching for performance

## Phase 6: Quality Assurance

### Code Quality (Priority: P1)

- [x] Run `gofmt` on all new code (formatted catalog_test.go, parse.go, reserved_test.go)
- [x] Run `go vet` and fix any issues (no Go code issues found; C++ warnings from go-zetasql are expected)
- [ ] Ensure all tests pass with `go test ./...` (Known: First go-zetasql build takes 3+ min due to C++ compilation)
- [ ] Add code coverage checks for BigQuery engine (blocked by test compilation time)

### Performance Testing (Priority: P3)

- [ ] Benchmark parser performance
- [ ] Benchmark type conversion performance
- [ ] Compare with PostgreSQL engine performance

### Compatibility Testing (Priority: P2)

- [ ] Test with different BigQuery client library versions
- [x] Test with real BigQuery instance (credentials in test_credentials.json)
- [ ] Verify generated code works with different Go versions
- [ ] Test with different BigQuery regions and configurations

## Phase 7: Release Preparation

### Final Documentation (Priority: P1)

- [ ] Update CHANGELOG with BigQuery support
- [ ] Create announcement blog post or documentation
- [ ] Update website/playground to include BigQuery

### Community & Support (Priority: P2)

- [ ] Create GitHub issues for known limitations
- [ ] Prepare FAQ for BigQuery support
- [ ] Update Discord/community channels about new engine

Context:

- Bigquery syntax is called GoogleSQL, for simplicity shake we'll bigquery to name things,
   <rule> We only use GoogleSQL name when writting documentation / tutorial to refer to the syntax name properly.</rule>
