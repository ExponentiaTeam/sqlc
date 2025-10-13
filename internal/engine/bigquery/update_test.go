//go:build bigquery

package bigquery

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func TestParseUpdateStatement(t *testing.T) {
	tests := []struct {
		name        string
		sql         string
		expectError bool
	}{
		{
			name:        "simple UPDATE with single column",
			sql:         "UPDATE products SET price = ? WHERE id = ?",
			expectError: false,
		},
		{
			name:        "UPDATE with multiple columns",
			sql:         "UPDATE products SET price = ?, stock_quantity = ?, updated_at = CURRENT_TIMESTAMP() WHERE id = ?",
			expectError: false,
		},
		{
			name:        "UPDATE with schema-qualified table",
			sql:         "UPDATE test_crud.products SET is_active = FALSE WHERE id = ?",
			expectError: false,
		},
		{
			name:        "UPDATE without WHERE clause",
			sql:         "UPDATE products SET price = ?",
			expectError: false,
		},
		{
			name:        "UPDATE with complex WHERE",
			sql:         "UPDATE products SET price = ? WHERE category = ? AND is_active = TRUE",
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

				updateStmt, ok := rawStmt.Stmt.(*ast.UpdateStmt)
				if !ok {
					t.Fatalf("Expected UpdateStmt, got %T", rawStmt.Stmt)
				}

				// Verify we have a target table
				if updateStmt.Relations == nil || len(updateStmt.Relations.Items) == 0 {
					t.Error("Expected target table in Relations")
				}

				// Verify we have SET items
				if updateStmt.TargetList == nil || len(updateStmt.TargetList.Items) == 0 {
					t.Error("Expected SET items in TargetList")
				}

				t.Logf("✓ Parsed UPDATE with %d SET items", len(updateStmt.TargetList.Items))
			}
		})
	}
}

func TestUpdateParameterCount(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name          string
		sql           string
		expectedCount int
	}{
		{
			name:          "UPDATE with 2 parameters",
			sql:           "UPDATE products SET price = ? WHERE id = ?",
			expectedCount: 2,
		},
		{
			name:          "UPDATE with 4 parameters",
			sql:           "UPDATE products SET price = ?, stock_quantity = ?, category = ? WHERE id = ?",
			expectedCount: 4,
		},
		{
			name:          "UPDATE with AND in WHERE",
			sql:           "UPDATE products SET price = ? WHERE category = ? AND is_active = TRUE",
			expectedCount: 2,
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
			countUpdateParams(stmts[0].Raw.Stmt, &paramCount)

			if paramCount != tt.expectedCount {
				t.Errorf("Expected %d parameters, found %d", tt.expectedCount, paramCount)
			} else {
				t.Logf("✓ Found %d parameters as expected", paramCount)
			}
		})
	}
}

// countUpdateParams recursively counts ParamRef nodes in UPDATE statements
func countUpdateParams(node interface{}, count *int) {
	if node == nil {
		return
	}

	switch n := node.(type) {
	case *ast.ParamRef:
		*count++
	case *ast.UpdateStmt:
		// Count parameters in SET clause (TargetList)
		if n.TargetList != nil {
			for _, item := range n.TargetList.Items {
				countUpdateParams(item, count)
			}
		}
		// Count parameters in WHERE clause
		if n.WhereClause != nil {
			countUpdateParams(n.WhereClause, count)
		}
	case *ast.ResTarget:
		if n.Val != nil {
			countUpdateParams(n.Val, count)
		}
	case *ast.A_Expr:
		if n.Lexpr != nil {
			countUpdateParams(n.Lexpr, count)
		}
		if n.Rexpr != nil {
			countUpdateParams(n.Rexpr, count)
		}
	case *ast.BoolExpr:
		if n.Args != nil {
			for _, arg := range n.Args.Items {
				countUpdateParams(arg, count)
			}
		}
	}
}
