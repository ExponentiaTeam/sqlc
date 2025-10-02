# Contributing to sqlc

Thank you for your interest in contributing to sqlc! This guide will help you understand our project structure, coding conventions, and development workflow.

## Project Overview

sqlc is a SQL compiler that generates type-safe code from SQL queries. The project is written in Go and supports multiple database engines including PostgreSQL, MySQL (Dolphin), and SQLite.

## Project Structure

```
sqlc/
├── cmd/                    # Command-line tools
│   ├── sqlc/              # Main sqlc CLI
│   └── sqlc-gen-json/     # JSON generator CLI
├── internal/              # Internal packages
│   ├── engine/           # Database engine implementations
│   │   ├── postgresql/   # PostgreSQL engine
│   │   ├── dolphin/      # MySQL engine
│   │   └── sqlite/       # SQLite engine
│   ├── compiler/         # SQL compilation logic
│   ├── codegen/          # Code generation for various languages
│   ├── sqltest/          # Testing utilities
│   └── ...
├── examples/             # Example projects
└── docs/                # Documentation
```

## Development Setup

### Prerequisites

- Go 1.21 or later
- Git
- Docker (optional, for running database tests)

### Building from Source

```bash
go build ./cmd/sqlc
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/engine/postgresql/...

# Run tests with verbose output
go test -v ./...
```

> **⚠️ BigQuery Engine Tests**: Running tests for `./internal/engine/bigquery/...` requires compiling [go-zetasql](https://github.com/goccy/go-zetasql), which includes C++ dependencies via cgo. The **first build can take 3+ minutes** to compile. Subsequent builds are cached and much faster. If tests timeout, increase the timeout with `-timeout` flag: `go test -timeout 10m ./internal/engine/bigquery/...`

## Adding a New Database Engine

To add support for a new database engine, follow these steps:

1. **Create the engine package** under `internal/engine/<engine-name>/`

2. **Implement required components:**
   - `catalog.go` - Define the catalog with schemas and system tables
   - `parse.go` - Implement SQL parsing for the engine
   - `convert.go` - Handle type conversions between SQL and target language types
   - `reserved.go` - Define reserved keywords for the engine

3. **Register the engine** in `internal/compiler/engine.go`

4. **Add configuration support** in `internal/config/` for the new engine type

5. **Create test utilities** in `internal/sqltest/local/<engine-name>.go`

6. **Add examples** under `examples/` showing usage with the new engine

7. **Update documentation** to include the new engine

### Example: PostgreSQL Engine Structure

The PostgreSQL engine serves as a good reference implementation:

```
internal/engine/postgresql/
├── catalog.go              # Catalog initialization
├── parse.go               # SQL parser
├── convert.go             # Type conversions
├── pg_catalog.go          # System catalog (pg_catalog schema)
├── information_schema.go  # Information schema
├── reserved.go            # Reserved keywords
└── analyzer/              # Static analysis tools
```

## Coding Conventions

### Go Style Guide

- Follow the [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofmt` to format your code
- Run `go vet` to catch common mistakes
- Prefer short, descriptive variable names
- Use package-level documentation comments

### Code Organization

- Keep packages focused and cohesive
- Minimize dependencies between packages
- Use interfaces to define contracts between components
- Place shared code in appropriate packages under `internal/`

### Naming Conventions

- **Files**: Use lowercase with underscores (e.g., `pg_catalog.go`)
- **Functions**: Use camelCase (e.g., `NewCatalog()`)
- **Types**: Use PascalCase (e.g., `Compiler`)
- **Constants**: Use PascalCase or UPPER_CASE depending on visibility

### Testing

- Write unit tests for new functionality
- Place tests in `*_test.go` files alongside the code
- Use table-driven tests where appropriate
- Test both success and error cases
- Use the `internal/sqltest/` utilities for database integration tests

Example test structure:
```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
        wantErr  bool
    }{
        // test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test logic
        })
    }
}
```

### Error Handling

- Return errors rather than panicking
- Wrap errors with context using `fmt.Errorf`
- Use descriptive error messages
- Handle errors at appropriate levels

### Documentation

- Add package-level documentation in `doc.go` files or at the top of main package files
- Document exported functions, types, and constants
- Use complete sentences in comments
- Start comments with the name of the thing being described

Example:
```go
// NewCatalog creates a new PostgreSQL catalog with the standard
// pg_catalog, information_schema, and pg_temp schemas.
func NewCatalog() *catalog.Catalog {
    // ...
}
```

## Testing Database Engines

### Local Testing

The `internal/sqltest/local/` package provides utilities for testing with real databases:

- Tests automatically spin up Docker containers if needed
- Set `POSTGRESQL_SERVER_URI`, `MYSQL_SERVER_URI`, etc. to use existing database servers
- Tests create temporary databases and clean up automatically

### Integration Tests

Integration tests are located throughout the codebase:
- `internal/engine/*/` packages contain engine-specific tests
- `internal/endtoend/testdata/` contains end-to-end test cases
- `examples/` serve as both documentation and integration tests

## Pull Request Process

1. **Fork and clone** the repository
2. **Create a feature branch** from `main`
3. **Make your changes** following the coding conventions
4. **Add tests** for new functionality
5. **Run tests** to ensure everything passes
6. **Commit your changes** with clear, descriptive commit messages
7. **Push to your fork** and submit a pull request
8. **Address review feedback** promptly

### Commit Message Guidelines

- Use the imperative mood ("Add feature" not "Added feature")
- Keep the first line under 72 characters
- Reference issues and pull requests where appropriate
- Provide context in the commit body if needed

Example:
```
Add BigQuery engine support

Implements a new BigQuery engine following the PostgreSQL engine
structure. Includes parser, catalog, and type conversion logic.

Closes #1234
```

## Getting Help

- Join the [Discord community](https://discord.gg/EcXzGe5SEs)
- Check the [documentation](https://docs.sqlc.dev)
- Open an issue for bugs or feature requests
- Ask questions in pull request discussions

## Code of Conduct

Be respectful, inclusive, and collaborative. We're all here to make sqlc better!

## License

By contributing to sqlc, you agree that your contributions will be licensed under the same license as the project.
