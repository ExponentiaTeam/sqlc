//go:build bigquery

package bigquery

import (
	"testing"

	"github.com/goccy/go-zetasql"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// TestParameterRecognition tests if go-zetasql correctly parses positional parameters
// in different query contexts. This is a minimal test to isolate the issue.
func TestParameterRecognition(t *testing.T) {
	tests := []struct {
		name        string
		sql         string
		expectError bool
	}{
		{
			name:        "single WHERE parameter",
			sql:         "SELECT * FROM t WHERE a = ?",
			expectError: false,
		},
		{
			name:        "two WHERE parameters",
			sql:         "SELECT * FROM t WHERE a = ? AND b = ?",
			expectError: false,
		},
		{
			name:        "only LIMIT",
			sql:         "SELECT * FROM t LIMIT ?",
			expectError: false,
		},
		{
			name:        "only LIMIT and OFFSET",
			sql:         "SELECT * FROM t LIMIT ? OFFSET ?",
			expectError: false,
		},
		{
			name:        "WHERE + LIMIT",
			sql:         "SELECT * FROM t WHERE a = ? LIMIT ?",
			expectError: false,
		},
		{
			name:        "WHERE + LIMIT + OFFSET",
			sql:         "SELECT * FROM t WHERE a = ? LIMIT ? OFFSET ?",
			expectError: false,
		},
		{
			name:        "Multiple WHERE + LIMIT + OFFSET",
			sql:         "SELECT * FROM t WHERE a = ? AND b = ? LIMIT ? OFFSET ?",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc := zetasql.NewParseResumeLocation(tt.sql)
			node, _, err := zetasql.ParseNextStatement(loc, nil)

			if tt.expectError && err == nil {
				t.Fatal("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if node == nil && !tt.expectError {
				t.Fatal("Expected node but got nil")
			}

			// Convert and count parameters
			if node != nil {
				sqlcNode, convertErr := convertStatement(node)
				if convertErr != nil {
					t.Fatalf("Convert error: %v", convertErr)
				}

				// Count ParamRef nodes in the converted AST
				paramCount := 0
				countParams(sqlcNode, &paramCount)

				t.Logf("SQL: %s", tt.sql)
				t.Logf("Found %d parameters after conversion", paramCount)

				// For the problematic cases, this should reveal if parameters are missing
			}
		})
	}
}

// countParams recursively counts ParamRef nodes in the AST
func countParams(node interface{}, count *int) {
	if node == nil {
		return
	}

	// This is a simplified version - would need to use astutils.Walk in real code
	// For now, just check the node type
	switch n := node.(type) {
	case *ast.ParamRef:
		*count++
	case *ast.SelectStmt:
		if n.WhereClause != nil {
			countParams(n.WhereClause, count)
		}
		if n.LimitCount != nil {
			countParams(n.LimitCount, count)
		}
		if n.LimitOffset != nil {
			countParams(n.LimitOffset, count)
		}
	case *ast.A_Expr:
		if n.Lexpr != nil {
			countParams(n.Lexpr, count)
		}
		if n.Rexpr != nil {
			countParams(n.Rexpr, count)
		}
	case *ast.BoolExpr:
		if n.Args != nil {
			for _, arg := range n.Args.Items {
				countParams(arg, count)
			}
		}
	}
}
