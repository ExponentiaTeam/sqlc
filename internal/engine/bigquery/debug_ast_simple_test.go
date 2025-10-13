//go:build bigquery

package bigquery

import (
	"strings"
	"testing"

	zetasqlast "github.com/goccy/go-zetasql/ast"
)

func TestDebugArrayASTSimple(t *testing.T) {
	parser := NewParser()

	sql := `CREATE TABLE test.products (
		id INT64,
		tags ARRAY<STRING>
	)`

	stmts, err := parser.Parse(strings.NewReader(sql))
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if len(stmts) != 1 {
		t.Fatalf("Expected 1 statement, got %d", len(stmts))
	}

	// Get the ZetaSQL AST node
	zetaNode := stmts[0].Raw.Stmt.(*zetasqlast.CreateTableStatementNode)

	// Use DebugString to see the AST structure
	debugStr := zetaNode.DebugString(10) // max depth 10
	t.Logf("AST Structure:\n%s", debugStr)

	// Get column definitions
	if zetaNode.ColumnDefinitionList() != nil {
		columnList := zetaNode.ColumnDefinitionList().Values()
		t.Logf("\nNumber of columns: %d", len(columnList))

		for i, col := range columnList {
			colDef, ok := col.(*zetasqlast.ColumnDefinitionNode)
			if !ok {
				continue
			}

			colName := colDef.Name()
			if colName != nil {
				t.Logf("\n=== Column %d: %s ===", i, colName.Name())
			}

			// Get the schema (type information)
			colSchema := colDef.Schema()
			if colSchema != nil {
				t.Logf("Schema DebugString:\n%s", colSchema.DebugString(10))
			}
		}
	}
}
