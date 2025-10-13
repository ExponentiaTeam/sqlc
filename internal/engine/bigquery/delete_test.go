//go:build bigquery

package bigquery

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func TestParseDeleteStatement(t *testing.T) {
	tests := []struct {
		name        string
		sql         string
		expectError bool
	}{
		{
			name:        "simple DELETE with WHERE",
			sql:         "DELETE FROM products WHERE id = ?",
			expectError: false,
		},
		{
			name:        "DELETE with schema-qualified table",
			sql:         "DELETE FROM test_crud.products WHERE id = ?",
			expectError: false,
		},
		{
			name:        "DELETE with complex WHERE",
			sql:         "DELETE FROM products WHERE category = ? AND is_active = FALSE",
			expectError: false,
		},
		{
			name:        "DELETE with OR condition",
			sql:         "DELETE FROM products WHERE stock_quantity = 0 OR is_active = FALSE",
			expectError: false,
		},
		{
			name:        "DELETE without WHERE (dangerous but valid)",
			sql:         "DELETE FROM products",
			expectError: false,
		},
	}

	parser := NewParser()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmts, err := parser.Parse(strings.NewReader(tt.sql))

			if tt.expectError && err == nil {
				t.Fatal("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if !tt.expectError {
				if len(stmts) != 1 {
					t.Fatalf("Expected 1 statement, got %d", len(stmts))
				}

				rawStmt := stmts[0].Raw
				if rawStmt == nil {
					t.Fatal("Expected RawStmt")
				}

				deleteStmt, ok := rawStmt.Stmt.(*ast.DeleteStmt)
				if !ok {
					t.Fatalf("Expected DeleteStmt, got %T", rawStmt.Stmt)
				}

				// Verify we have a target table
				if deleteStmt.Relations == nil || len(deleteStmt.Relations.Items) == 0 {
					t.Error("Expected target table in Relations")
				}

				t.Logf("✓ Parsed DELETE successfully")
			}
		})
	}
}

func TestDeleteParameterCount(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name          string
		sql           string
		expectedCount int
	}{
		{
			name:          "DELETE with 1 parameter",
			sql:           "DELETE FROM products WHERE id = ?",
			expectedCount: 1,
		},
		{
			name:          "DELETE with 2 parameters (AND)",
			sql:           "DELETE FROM products WHERE category = ? AND price < ?",
			expectedCount: 2,
		},
		{
			name:          "DELETE with 2 parameters (OR)",
			sql:           "DELETE FROM products WHERE id = ? OR name = ?",
			expectedCount: 2,
		},
		{
			name:          "DELETE without parameters",
			sql:           "DELETE FROM products WHERE is_active = FALSE",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmts, err := parser.Parse(strings.NewReader(tt.sql))
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			if len(stmts) != 1 {
				t.Fatalf("Expected 1 statement, got %d", len(stmts))
			}

			// Count parameters
			paramCount := 0
			countDeleteParams(stmts[0].Raw.Stmt, &paramCount)

			if paramCount != tt.expectedCount {
				t.Errorf("Expected %d parameters, found %d", tt.expectedCount, paramCount)
			} else {
				t.Logf("✓ Found %d parameters as expected", paramCount)
			}
		})
	}
}

// countDeleteParams recursively counts ParamRef nodes in DELETE statements
func countDeleteParams(node interface{}, count *int) {
	if node == nil {
		return
	}

	switch n := node.(type) {
	case *ast.ParamRef:
		*count++
	case *ast.DeleteStmt:
		// Count parameters in WHERE clause
		if n.WhereClause != nil {
			countDeleteParams(n.WhereClause, count)
		}
	case *ast.A_Expr:
		if n.Lexpr != nil {
			countDeleteParams(n.Lexpr, count)
		}
		if n.Rexpr != nil {
			countDeleteParams(n.Rexpr, count)
		}
	case *ast.BoolExpr:
		if n.Args != nil {
			for _, arg := range n.Args.Items {
				countDeleteParams(arg, count)
			}
		}
	}
}
