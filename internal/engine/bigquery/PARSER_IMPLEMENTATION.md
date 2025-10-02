# BigQuery Parser Implementation Guide

## Overview
This document outlines the plan to integrate ZetaSQL (via go-zetasql) into the BigQuery engine's parse.go.

## Dependencies

### go-zetasql
- **Repository**: https://github.com/goccy/go-zetasql
- **Package**: `github.com/goccy/go-zetasql`
- **Build Requirements**:
  - `CGO_ENABLED=1` environment variable
  - `clang++` compiler (recommended)
  - Initial build compiles all ZetaSQL dependencies

## API Usage

### Basic Parsing
```go
import "github.com/goccy/go-zetasql"

stmt, err := zetasql.ParseStatement(sqlQuery, nil)
if err != nil {
    return nil, err
}
```

### Advanced Parsing with Catalog
```go
catalog := types.NewSimpleCatalog("catalog")
catalog.AddTable(types.NewSimpleTable("table_name", columns))

out, err := zetasql.AnalyzeStatement(query, catalog, nil)
if err != nil {
    return nil, err
}
```

## Integration Plan

### Phase 1: Basic Integration
1. Add go-zetasql dependency to go.mod
2. Update parse.go to use `zetasql.ParseStatement()`
3. Convert ZetaSQL AST nodes to sqlc internal AST nodes
4. Handle basic statement types: SELECT, INSERT, UPDATE, DELETE

### Phase 2: AST Conversion
Create conversion functions similar to PostgreSQL's approach:
- `convertNode()` - main dispatcher
- `convertSelectStmt()`
- `convertInsertStmt()`
- `convertUpdateStmt()`
- `convertDeleteStmt()`
- Type-specific converters

### Phase 3: Catalog Integration
1. Use catalog.Catalog to provide schema context to ZetaSQL
2. Implement `AnalyzeStatement()` for more accurate parsing
3. Support schema lookup and type checking

### Phase 4: GoogleSQL-Specific Features
Handle BigQuery-specific syntax:
- Backtick identifiers (```table_name```)
- ARRAY and STRUCT literals
- Table path syntax (`project.dataset.table`)
- Parameterized types
- @ parameter syntax

## Implementation Template

```go
package bigquery

import (
	"errors"
	"fmt"
	"io"

	"github.com/goccy/go-zetasql"
	"github.com/sqlc-dev/sqlc/internal/source"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func (p *Parser) Parse(r io.Reader) ([]ast.Statement, error) {
	contents, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	sqlQuery := string(contents)

	// Parse using ZetaSQL
	zetaNode, err := zetasql.ParseStatement(sqlQuery, nil)
	if err != nil {
		return nil, normalizeError(err)
	}

	// Convert ZetaSQL AST to sqlc AST
	stmts, err := convertZetaSQLNode(zetaNode)
	if err != nil {
		return nil, err
	}

	return stmts, nil
}

func convertZetaSQLNode(node interface{}) ([]ast.Statement, error) {
	// TODO: Implement conversion logic
	// This will be similar to postgresql/parse.go's translate() function
	return nil, fmt.Errorf("ZetaSQL AST conversion not yet implemented")
}

func normalizeError(err error) error {
	// Convert ZetaSQL errors to sqlc error format
	// Similar to postgresql's normalizeErr()
	return err
}
```

## Testing Strategy

### Unit Tests
1. Test parsing of basic SQL statements
2. Test GoogleSQL-specific syntax
3. Test error handling and reporting

### Integration Tests
1. Parse actual BigQuery queries from examples
2. Verify AST conversion correctness
3. Test with schema catalog context

## Challenges & Considerations

### CGO Dependency
- Requires C++ compiler toolchain
- May complicate builds and cross-compilation
- Consider documenting setup requirements clearly

### AST Mapping
- ZetaSQL AST may differ significantly from PostgreSQL AST
- May need extensive mapping logic
- Consider creating helper functions for common patterns

### Performance
- Initial build time may be significant
- Runtime performance should be good once compiled
- Consider caching parsed results if applicable

## Alternative Approaches

If go-zetasql proves difficult to integrate:

1. **Use PostgreSQL parser as approximation**
   - GoogleSQL is similar to PostgreSQL
   - Would miss BigQuery-specific features
   - Simpler to implement

2. **Create minimal custom parser**
   - Parse only supported subset
   - Focus on common query patterns
   - More maintainable but less complete

3. **Use ZetaSQL via gRPC/REST**
   - Run ZetaSQL parser as separate service
   - Call via network
   - Adds deployment complexity

## Next Steps

1. Add go-zetasql to dependencies
2. Create basic Parse() implementation
3. Implement AST conversion for SELECT statements
4. Expand to other statement types
5. Add comprehensive tests
6. Document any limitations

## Resources

- ZetaSQL GitHub: https://github.com/google/zetasql
- go-zetasql GitHub: https://github.com/goccy/go-zetasql
- GoogleSQL Reference: https://cloud.google.com/bigquery/docs/reference/standard-sql/
- sqlc PostgreSQL Parser: internal/engine/postgresql/parse.go (reference implementation)
