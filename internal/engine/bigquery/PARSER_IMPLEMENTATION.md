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

## ZetaSQL AST Structure Guide

### Node Hierarchy Diagrams

Understanding the ZetaSQL AST hierarchy is crucial for successful conversion. Here's how nodes are organized:

#### Statement Hierarchy

```
zetasql.ParseStatement() returns:
    ↓
StatementNode (interface)
    ↓
Type assertion to concrete types:
    ├─ QueryStatementNode (SELECT queries)
    │   ↓
    │   .Query() → QueryNode
    │       ↓
    │       .QueryExpr() → QueryExpressionNode (interface)
    │           ↓
    │           Type assertion:
    │           ├─ SelectNode
    │           ├─ SetOperationNode (UNION, INTERSECT, EXCEPT)
    │           └─ QueryNode (subquery)
    │
    ├─ InsertStatementNode
    │   ├─ .TargetPath() → PathExpressionNode (table)
    │   ├─ .ColumnList() → ColumnListNode
    │   ├─ .Query() → QueryNode (for INSERT...SELECT)
    │   └─ .Returning() → ReturningClauseNode
    │
    ├─ UpdateStatementNode
    │   ├─ .TargetPath() → PathExpressionNode (table)
    │   ├─ .UpdateItemList() → UpdateItemListNode
    │   ├─ .Where() → ExpressionNode
    │   ├─ .FromClause() → FromClauseNode
    │   └─ .Returning() → ReturningClauseNode
    │
    └─ DeleteStatementNode
        ├─ .TargetPath() → PathExpressionNode (table)
        ├─ .Where() → ExpressionNode
        └─ .Returning() → ReturningClauseNode
```

#### SELECT Statement Structure

```
SelectNode
    ├─ .SelectList() → SelectListNode
    │   └─ .ColumnsLength(), .Column(i) → SelectColumnNode
    │       ├─ .Expression() → ExpressionNode
    │       └─ .Alias() → AliasNode
    │
    ├─ .FromClause() → FromClauseNode
    │   └─ .TableExpression() → TableExpressionNode (interface)
    │       ├─ TablePathExpressionNode (simple table)
    │       ├─ JoinNode (JOIN expressions)
    │       ├─ TableSubqueryNode (subquery)
    │       └─ UnnestExpressionNode (UNNEST)
    │
    ├─ .WhereClause() → WhereClauseNode
    │   └─ .Expression() → ExpressionNode
    │
    ├─ .GroupBy() → GroupByNode
    │   └─ .GroupingItemsLength(), .GroupingItem(i) → GroupingItemNode
    │
    ├─ .Having() → HavingNode
    │   └─ .Expression() → ExpressionNode
    │
    ├─ .WindowClause() → WindowClauseNode
    │   └─ .WindowsLength(), .Window(i) → WindowDefinitionNode
    │
    └─ .Distinct() → bool
```

#### Expression Node Types

```
ExpressionNode (interface) - requires type assertion
    ├─ PathExpressionNode (column/table references)
    │   └─ .NamesLength(), .Name(i) → IdentifierNode
    │
    ├─ IntLiteralNode
    │   └─ .Image() → string
    │
    ├─ StringLiteralNode
    │   └─ .StringValue() → string
    │
    ├─ BooleanLiteralNode
    │   └─ .Value() → bool
    │
    ├─ BinaryExpressionNode (a + b, a = b, etc.)
    │   ├─ .Lhs() → ExpressionNode
    │   ├─ .Rhs() → ExpressionNode
    │   └─ .Op() → BinaryOp
    │
    ├─ UnaryExpressionNode (NOT, -, etc.)
    │   ├─ .Operand() → ExpressionNode
    │   └─ .Op() → UnaryOp
    │
    ├─ FunctionCallNode
    │   ├─ .Function() → ExpressionNode (usually PathExpressionNode)
    │   ├─ .ArgumentsLength(), .Argument(i) → ExpressionNode
    │   └─ .IsStar() → bool (for COUNT(*))
    │
    ├─ CastExpressionNode
    │   ├─ .Expression() → ExpressionNode
    │   └─ .Type() → TypeNode
    │
    ├─ CaseExpressionNode
    │   ├─ .Expression() → ExpressionNode (optional - for CASE expr WHEN)
    │   ├─ .ArgumentsLength(), .Argument(i) → ExpressionNode (WHEN/THEN pairs)
    │   └─ .ElseResult() → ExpressionNode
    │
    ├─ ArrayConstructorNode
    │   └─ .ElementsLength(), .Element(i) → ExpressionNode
    │
    ├─ StructConstructorNode
    │   └─ .FieldExpressionsLength(), .FieldExpression(i) → ExpressionNode
    │
    ├─ StarNode (SELECT *)
    │
    └─ SubqueryExpressionNode
        └─ .Query() → QueryNode
```

### Common Iteration Patterns

ZetaSQL uses a consistent pattern for collections: `Length()` method + indexed access. Here are the most common patterns:

#### Pattern 1: Iterating SELECT Columns

```go
func convertSelectList(node *zetasqlast.SelectListNode) *ast.List {
    if node == nil {
        return &ast.List{}
    }

    list := &ast.List{}
    // Pattern: XxxLength() returns count, Xxx(i) returns item at index i
    for i := 0; i < node.ColumnsLength(); i++ {
        col := node.Column(i)
        if col != nil {
            list.Items = append(list.Items, convertSelectColumn(col))
        }
    }
    return list
}
```

#### Pattern 2: Iterating Path Names (for table/column references)

```go
func convertPathExpression(node *zetasqlast.PathExpressionNode) []string {
    if node == nil {
        return nil
    }

    var parts []string
    // Extract all parts of the path (e.g., project.dataset.table)
    for i := 0; i < node.NamesLength(); i++ {
        name := node.Name(i)
        if name != nil {
            parts = append(parts, name.IdString())
        }
    }
    return parts
}
```

#### Pattern 3: Iterating Function Arguments

```go
func convertFunctionCall(node *zetasqlast.FunctionCallNode) *ast.FuncCall {
    funcCall := &ast.FuncCall{
        Args: &ast.List{},
    }

    // Convert each argument
    for i := 0; i < node.ArgumentsLength(); i++ {
        arg := node.Argument(i)
        if arg != nil {
            funcCall.Args.Items = append(funcCall.Args.Items, convertExpression(arg))
        }
    }

    return funcCall
}
```

#### Pattern 4: Iterating GROUP BY Items

```go
func convertGroupBy(node *zetasqlast.GroupByNode) *ast.List {
    if node == nil {
        return nil
    }

    list := &ast.List{}
    for i := 0; i < node.GroupingItemsLength(); i++ {
        item := node.GroupingItem(i)
        if item != nil {
            list.Items = append(list.Items, convertNode(item))
        }
    }
    return list
}
```

#### Pattern 5: Iterating UPDATE SET Items

```go
func convertUpdateItems(node *zetasqlast.UpdateItemListNode) *ast.List {
    if node == nil {
        return &ast.List{}
    }

    list := &ast.List{}
    for i := 0; i < node.UpdateItemsLength(); i++ {
        item := node.UpdateItem(i)
        if item != nil {
            target := &ast.ResTarget{}

            if setVal := item.SetValue(); setVal != nil {
                // Get column name
                if path := setVal.Path(); path != nil {
                    // ... extract column name
                }
                // Get value expression
                if expr := setVal.Value(); expr != nil {
                    target.Val = convertExpression(expr)
                }
            }

            list.Items = append(list.Items, target)
        }
    }
    return list
}
```

### Expression Type Switch Template

Use this template as a starting point for converting expressions. This pattern is used throughout convert.go:

```go
func convertExpression(node zetasqlast.ExpressionNode) ast.Node {
    if node == nil {
        return nil
    }

    // Type switch on ExpressionNode interface
    switch expr := node.(type) {

    // Path expressions (columns, table references)
    case *zetasqlast.PathExpressionNode:
        return convertColumnRef(expr)

    // Literals
    case *zetasqlast.IntLiteralNode:
        return &ast.A_Const{
            Val: &ast.Integer{
                // Parse expr.Image() to get value
            },
        }

    case *zetasqlast.StringLiteralNode:
        return &ast.A_Const{
            Val: &ast.String{
                Str: expr.StringValue(),
            },
        }

    case *zetasqlast.BooleanLiteralNode:
        return &ast.A_Const{
            Val: &ast.Boolean{
                Bool: expr.Value(),
            },
        }

    case *zetasqlast.FloatLiteralNode:
        return &ast.A_Const{
            Val: &ast.Float{
                // Parse expr.Image() to get value
            },
        }

    case *zetasqlast.NullLiteralNode:
        return &ast.A_Const{
            Isnull: true,
        }

    // Binary operations (=, <, >, +, -, AND, OR, etc.)
    case *zetasqlast.BinaryExpressionNode:
        return &ast.A_Expr{
            Kind:   ast.AEXPR_OP,
            Lexpr:  convertExpression(expr.Lhs()),
            Rexpr:  convertExpression(expr.Rhs()),
            Name:   &ast.List{Items: []ast.Node{&ast.String{Str: opToString(expr.Op())}}},
        }

    // Unary operations (NOT, -, etc.)
    case *zetasqlast.UnaryExpressionNode:
        return &ast.A_Expr{
            Kind:  ast.AEXPR_OP,
            Rexpr: convertExpression(expr.Operand()),
            Name:  &ast.List{Items: []ast.Node{&ast.String{Str: unaryOpToString(expr.Op())}}},
        }

    // Function calls
    case *zetasqlast.FunctionCallNode:
        return convertFunctionCall(expr)

    // CAST expressions
    case *zetasqlast.CastExpressionNode:
        return &ast.TypeCast{
            Arg:      convertExpression(expr.Expression()),
            TypeName: convertType(expr.Type()),
        }

    // CASE expressions
    case *zetasqlast.CaseValueExpressionNode:
        caseExpr := &ast.CaseExpr{
            Arg:  convertExpression(expr.Expression()),
            Args: &ast.List{},
        }
        // Convert WHEN/THEN pairs
        for i := 0; i < expr.ArgumentsLength(); i++ {
            arg := expr.Argument(i)
            if arg != nil {
                caseExpr.Args.Items = append(caseExpr.Args.Items, convertExpression(arg))
            }
        }
        if elseResult := expr.ElseResult(); elseResult != nil {
            caseExpr.Defresult = convertExpression(elseResult)
        }
        return caseExpr

    // ARRAY constructor [1, 2, 3]
    case *zetasqlast.ArrayConstructorNode:
        arrayExpr := &ast.A_ArrayExpr{
            Elements: &ast.List{},
        }
        for i := 0; i < expr.ElementsLength(); i++ {
            elem := expr.Element(i)
            if elem != nil {
                arrayExpr.Elements.Items = append(arrayExpr.Elements.Items, convertExpression(elem))
            }
        }
        return arrayExpr

    // STRUCT constructor STRUCT(1, 'foo')
    case *zetasqlast.StructConstructorNode:
        // Convert to row expression or custom struct type
        rowExpr := &ast.RowExpr{
            Args: &ast.List{},
        }
        for i := 0; i < expr.FieldExpressionsLength(); i++ {
            field := expr.FieldExpression(i)
            if field != nil {
                rowExpr.Args.Items = append(rowExpr.Args.Items, convertExpression(field))
            }
        }
        return rowExpr

    // Subquery expressions
    case *zetasqlast.ExpressionSubqueryNode:
        return &ast.SubLink{
            Subselect: convertQuery(expr.Query()),
        }

    // Star (for SELECT *)
    case *zetasqlast.StarNode:
        return &ast.ColumnRef{Name: "*"}

    // IN expression (a IN (1, 2, 3))
    case *zetasqlast.InExpressionNode:
        return &ast.A_Expr{
            Kind:  ast.AEXPR_IN,
            Lexpr: convertExpression(expr.Lhs()),
            Rexpr: convertInList(expr.InList()),
        }

    // BETWEEN expression (a BETWEEN 1 AND 10)
    case *zetasqlast.BetweenExpressionNode:
        return &ast.A_Expr{
            Kind:  ast.AEXPR_BETWEEN,
            Lexpr: convertExpression(expr.Lhs()),
            Rexpr: &ast.List{
                Items: []ast.Node{
                    convertExpression(expr.Low()),
                    convertExpression(expr.High()),
                },
            },
        }

    // Parameterized expressions (@param or ?)
    case *zetasqlast.ParameterExprNode:
        return &ast.ParamRef{
            Number: expr.Position(),
        }

    default:
        // For unsupported expression types, return TODO
        // This allows partial functionality while development continues
        return &ast.TODO{}
    }
}
```

### Dual-Purpose Pattern: convertPathExpression

One of the most important patterns in the converter is `convertPathExpression`, which handles both table references AND column references contextually. Understanding this dual purpose is crucial:

```go
// convertPathExpression converts a path expression to EITHER:
// - A RangeVar (table reference) in FROM/INTO/UPDATE/DELETE contexts
// - A ColumnRef (column reference) in SELECT/WHERE/expression contexts
func convertPathExpression(node *zetasqlast.PathExpressionNode) ast.Node {
    if node == nil {
        return &ast.TODO{}
    }

    // Extract path parts (e.g., ["project", "dataset", "table"] or ["table", "column"])
    var parts []string
    for i := 0; i < node.NamesLength(); i++ {
        name := node.Name(i)
        if name != nil {
            parts = append(parts, name.IdString())
        }
    }

    if len(parts) == 0 {
        return &ast.TODO{}
    }

    // Context determines interpretation:
    // - Called from FROM/INTO/UPDATE target: returns RangeVar
    // - Called from expression context: returns ColumnRef

    // Default to RangeVar for table references
    // The last part is always the table/column name
    rangeVar := &ast.RangeVar{
        Relname: &parts[len(parts)-1],
    }

    // Handle multi-part paths:
    // - 1 part: table OR column (context-dependent)
    // - 2 parts: schema.table OR table.column
    // - 3 parts: project.dataset.table (BigQuery specific)
    if len(parts) == 2 {
        rangeVar.Schemaname = &parts[0]
    } else if len(parts) == 3 {
        rangeVar.Catalogname = &parts[0]
        rangeVar.Schemaname = &parts[1]
    }

    return rangeVar
}

// When used in expression context, convert to ColumnRef:
func convertColumnRef(node *zetasqlast.PathExpressionNode) ast.Node {
    var parts []string
    for i := 0; i < node.NamesLength(); i++ {
        name := node.Name(i)
        if name != nil {
            parts = append(parts, name.IdString())
        }
    }

    if len(parts) == 0 {
        return &ast.TODO{}
    }

    // For column refs, just use the last part as column name
    // Table qualification is handled elsewhere in the AST
    return &ast.ColumnRef{Name: parts[len(parts)-1]}
}
```

**Usage Examples:**

```go
// Example 1: FROM clause (table reference)
func convertFromClause(node *zetasqlast.FromClauseNode) *ast.List {
    list := &ast.List{}
    if tableExpr := node.TableExpression(); tableExpr != nil {
        // This returns RangeVar for "users" or "project.dataset.users"
        list.Items = append(list.Items, convertNode(tableExpr))
    }
    return list
}

// Example 2: WHERE clause (column reference)
func convertWhereClause(node *zetasqlast.WhereClauseNode) ast.Node {
    if expr := node.Expression(); expr != nil {
        // PathExpression in expression context becomes ColumnRef
        return convertExpression(expr)
    }
    return nil
}

// Example 3: INSERT target (table reference)
func convertInsertStatement(node *zetasqlast.InsertStatementNode) (ast.Node, error) {
    stmt := &ast.InsertStmt{}

    // TargetPath is a table reference
    if targetPath := node.TargetPath(); targetPath != nil {
        if pathExpr, ok := targetPath.(*zetasqlast.PathExpressionNode); ok {
            // Returns RangeVar for table
            stmt.Relation = convertPathExpression(pathExpr).(*ast.RangeVar)
        }
    }

    return stmt, nil
}
```

### Debug Tips and Tools

Here are practical debugging techniques discovered during implementation:

#### Discovering Node Types

Use `go doc` to quickly discover available node types:

```bash
# List all node types
go doc github.com/goccy/go-zetasql/ast | grep 'type.*Node'

# Find statement nodes
go doc github.com/goccy/go-zetasql/ast | grep -i 'statement.*Node'

# Find expression nodes
go doc github.com/goccy/go-zetasql/ast | grep -i 'expression.*Node'

# Search for specific functionality
go doc github.com/goccy/go-zetasql/ast | grep -i 'select'
```

#### Examining Node Methods

To see what methods are available on a specific node:

```bash
# See all methods on SelectNode
go doc github.com/goccy/go-zetasql/ast SelectNode

# See all methods on QueryStatementNode
go doc github.com/goccy/go-zetasql/ast.QueryStatementNode

# See all methods on FunctionCallNode
go doc github.com/goccy/go-zetasql/ast.FunctionCallNode
```

#### Common Method Patterns

ZetaSQL follows consistent naming conventions:

- **Collection size**: `XxxLength()` returns count
- **Collection access**: `Xxx(i)` returns item at index `i`
- **Child node**: `Xxx()` returns child node (e.g., `.Query()`, `.Expression()`)
- **Property**: `IsXxx()` returns boolean (e.g., `.IsStar()`, `.Distinct()`)
- **String value**: `XxxValue()` or `IdString()` returns string

#### Debugging AST Structure

Add temporary debug logging to understand node structure:

```go
func convertNode(node zetasqlast.Node) ast.Node {
    if node == nil {
        return nil
    }

    // Temporary: Log node type to understand structure
    fmt.Printf("Converting node type: %T\n", node)

    switch n := node.(type) {
    case *zetasqlast.SelectNode:
        return convertSelectNode(n)
    // ...
    }
}
```

#### Using ZetaSQL's Unparse

ZetaSQL provides `Unparse()` to convert AST back to SQL, useful for validation:

```go
import "github.com/goccy/go-zetasql"

func debugParseResult(node zetasqlast.StatementNode) {
    // Convert AST back to SQL to see what was parsed
    sql := zetasql.Unparse(node)
    fmt.Printf("Parsed SQL: %s\n", sql)
}
```

#### Testing Individual Queries

Create focused test cases for debugging:

```go
func TestDebugSpecificQuery(t *testing.T) {
    parser := NewParser()

    // Test specific problematic query
    sql := "SELECT id FROM users WHERE status = 'active'"
    reader := strings.NewReader(sql)

    stmts, err := parser.Parse(reader)
    if err != nil {
        t.Fatalf("Parse failed: %v", err)
    }

    // Add assertions or print structure
    t.Logf("Parsed statements: %+v", stmts)
}
```

#### CGO Build Tips

The initial build with go-zetasql takes 2+ minutes due to C++ compilation:

```bash
# Structure all your code BEFORE attempting to compile
# This saves repeated long build cycles

# Build with verbose output to see progress
CGO_ENABLED=1 go build -v ./internal/engine/bigquery/

# Build once, then use go test without rebuilding
CGO_ENABLED=1 go test -c ./internal/engine/bigquery/
./bigquery.test -test.run TestYourTest

# Cache the build for faster iteration
go build -o /tmp/parser-test ./internal/engine/bigquery/ && \
  go test ./internal/engine/bigquery/
```

#### Common Pitfalls

1. **Nil Check Everything**: ZetaSQL returns nil for optional nodes frequently
   ```go
   if selectList := node.SelectList(); selectList != nil {
       // Always check before using
   }
   ```

2. **Type Assertions**: Remember to check type assertion success
   ```go
   if selectNode, ok := queryExpr.(*zetasqlast.SelectNode); ok {
       // Use selectNode safely
   }
   ```

3. **Method vs Property**: Some nodes use methods that look like properties
   ```go
   node.Distinct()  // Method returning bool, needs ()
   node.Query()     // Method returning child node
   ```

4. **Index vs Length**: Collections use 0-based indexing with Length() method
   ```go
   for i := 0; i < node.ColumnsLength(); i++ {  // Not <= Length()
       col := node.Column(i)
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
