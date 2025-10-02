# CLAUDE.md Optimization Suggestions

Based on the project structure analysis, here are recommendations to optimize CLAUDE.md for better context management:

## Suggested Additional Instructions

Add these instructions to CLAUDE.md after the existing rules:

### Project Context

```markdown
## Project Context for BigQuery Implementation

- This is a SQL compiler project written in Go that generates type-safe code from SQL
- Primary focus: Adding BigQuery/GoogleSQL support similar to existing PostgreSQL, MySQL (Dolphin), and SQLite engines
- Key architecture pattern: Each database engine lives under `internal/engine/<engine-name>/`

## Key Files to Focus On

When implementing BigQuery support, these are the most relevant files:

1. **Engine Implementation Pattern**:
   - Reference: `internal/engine/postgresql/` (closest to GoogleSQL syntax)
   - Required files: `catalog.go`, `parse.go`, `convert.go`, `reserved.go`

2. **Engine Registration**:
   - `internal/compiler/engine.go` - Where engines are registered
   - `internal/config/` - Engine configuration

3. **Testing Infrastructure**:
   - `internal/sqltest/local/postgres.go` - Test utility pattern to follow

4. **Documentation**:
   - `docs/CONTRIBUTING.md` - Project conventions and guidelines
   - `README.md` - User-facing documentation

## Context Optimization - Suggested Ignore Patterns

To reduce noise and focus on relevant code, consider ignoring:

```
# Generated code
**/*.pb.go
**/*_vtproto.pb.go

# Test fixtures (read only when specifically needed)
**/testdata/**
internal/endtoend/testdata/**

# Examples (reference only when needed)
examples/**

# Non-BigQuery engines (unless comparing implementation patterns)
internal/engine/sqlite/** (except when checking patterns)
internal/engine/dolphin/** (except when checking patterns)

# Build artifacts
bin/**
dist/**
*.test
```

## Workflow Optimization Tips

1. **Parallel Work**: Create additional agents for:
   - Testing implementation (`@claudia_2`)
   - Documentation updates (`@claudia_docs`)
   - Example creation (`@claudia_examples`)

2. **Incremental Commits**: Commit after each major component:
   - Basic engine structure
   - Parser implementation
   - Type conversion
   - Test infrastructure
   - Documentation

3. **Focus Areas by Priority**:
   - P0: Core engine (`internal/engine/bigquery/`)
   - P1: Compiler integration (`internal/compiler/`)
   - P2: Test infrastructure (`internal/sqltest/`)
   - P3: Examples and documentation
```

## Recommended CLAUDE.md Updates

### Add after existing rules:

```markdown
## Development Workflow

- Work incrementally: implement core functionality before expanding to edge cases
- Follow the pattern established by PostgreSQL engine (closest to GoogleSQL)
- Run `go test ./...` before committing to ensure no regressions
- Update documentation as you implement features

## Context Management

When working on BigQuery support:
- Focus on `internal/engine/bigquery/` primarily
- Reference `internal/engine/postgresql/` for patterns
- Check `internal/compiler/engine.go` for integration points
- Ignore generated `.pb.go` files and testdata unless specifically debugging

## Code Quality Standards

- Follow Go conventions documented in `docs/CONTRIBUTING.md`
- Use `gofmt` for formatting
- Write unit tests for new functionality
- Keep functions focused and well-documented
```

## Implementation Notes

### BigQuery-Specific Considerations

1. **GoogleSQL vs BigQuery Naming**:
   - Use "bigquery" for package names, file paths, and code identifiers
   - Use "GoogleSQL" only in user-facing documentation and comments

2. **Type System**:
   - BigQuery has unique types: ARRAY, STRUCT, GEOGRAPHY, etc.
   - Will need custom type conversion logic in `convert.go`

3. **Catalog System**:
   - BigQuery uses INFORMATION_SCHEMA (similar to PostgreSQL)
   - No direct system catalog access like PostgreSQL's pg_catalog

4. **Parser Requirements**:
   - GoogleSQL is close to PostgreSQL but has differences:
     - Different function names
     - STRUCT and ARRAY literals
     - Backtick identifiers
     - Different DDL syntax for some statements

## Testing Strategy

1. Create `internal/sqltest/local/bigquery.go` following the PostgreSQL pattern
2. Set up BigQuery emulator or require `BIGQUERY_PROJECT_ID` environment variable
3. Create test cases in `examples/authors/bigquery/` to match other engines
