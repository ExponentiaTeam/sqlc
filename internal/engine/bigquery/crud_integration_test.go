//go:build bigquery

package bigquery

import (
	"os"
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// TestCRUDQueriesIntegration tests parsing all CRUD queries from crud_queries.sql
func TestCRUDQueriesIntegration(t *testing.T) {
	crudFilePath := "../../../test_simple/crud_queries.sql"

	// Check if file exists
	if _, err := os.Stat(crudFilePath); os.IsNotExist(err) {
		t.Skip("crud_queries.sql not found, skipping integration test")
	}

	file, err := os.Open(crudFilePath)
	if err != nil {
		t.Fatalf("Failed to open crud_queries.sql: %v", err)
	}
	defer file.Close()

	parser := NewParser()
	stmts, err := parser.Parse(file)
	if err != nil {
		t.Fatalf("Failed to parse CRUD queries: %v", err)
	}

	t.Logf("Parsed %d statements from crud_queries.sql", len(stmts))

	// Expected query types based on crud_queries.sql
	expectedQueries := map[string]string{
		"CreateProduct":              "INSERT",
		"CreateProducts":             "INSERT",
		"GetProduct":                 "SELECT",
		"ListActiveProducts":         "SELECT",
		"ListProductsByCategory":     "SELECT",
		"SearchProducts":             "SELECT",
		"UpdateProductStock":         "UPDATE",
		"DeactivateProduct":          "UPDATE",
		"UpdateProduct":              "UPDATE",
		"DeleteProduct":              "DELETE",
		"DeleteInactiveProducts":     "DELETE",
		"DeleteProductsByCategory":   "DELETE",
	}

	// Track which statement types we found
	foundTypes := make(map[string]int)

	for i, stmt := range stmts {
		if stmt.Raw == nil {
			t.Errorf("Statement %d has nil Raw", i)
			continue
		}

		switch stmt.Raw.Stmt.(type) {
		case *ast.InsertStmt:
			foundTypes["INSERT"]++
			t.Logf("✓ Statement %d: INSERT", i+1)
		case *ast.SelectStmt:
			foundTypes["SELECT"]++
			t.Logf("✓ Statement %d: SELECT", i+1)
		case *ast.UpdateStmt:
			foundTypes["UPDATE"]++
			t.Logf("✓ Statement %d: UPDATE", i+1)
		case *ast.DeleteStmt:
			foundTypes["DELETE"]++
			t.Logf("✓ Statement %d: DELETE", i+1)
		default:
			t.Errorf("Statement %d: unexpected type %T", i+1, stmt.Raw.Stmt)
		}
	}

	// Verify we have all CRUD operations
	if foundTypes["INSERT"] == 0 {
		t.Error("No INSERT statements found")
	}
	if foundTypes["SELECT"] == 0 {
		t.Error("No SELECT statements found")
	}
	if foundTypes["UPDATE"] == 0 {
		t.Error("No UPDATE statements found")
	}
	if foundTypes["DELETE"] == 0 {
		t.Error("No DELETE statements found")
	}

	t.Logf("\n📊 CRUD Coverage Summary:")
	t.Logf("  CREATE (INSERT): %d queries", foundTypes["INSERT"])
	t.Logf("  READ (SELECT):   %d queries", foundTypes["SELECT"])
	t.Logf("  UPDATE:          %d queries", foundTypes["UPDATE"])
	t.Logf("  DELETE:          %d queries", foundTypes["DELETE"])
	t.Logf("  Total:           %d queries", len(stmts))

	if len(stmts) != len(expectedQueries) {
		t.Logf("⚠️  Expected %d queries, found %d", len(expectedQueries), len(stmts))
	}
}

// TestCRUDParametersWithAND verifies that queries with AND in WHERE clauses
// correctly parse all parameters
func TestCRUDParametersWithAND(t *testing.T) {
	parser := NewParser()

	// Test the specific query pattern from crud_queries.sql that uses AND
	simpleSQL := "SELECT * FROM test_crud.products WHERE category = ? AND is_active = TRUE LIMIT ? OFFSET ?"
	stmts, err := parser.Parse(strings.NewReader(simpleSQL))
	if err != nil {
		t.Fatalf("Failed to parse query with AND: %v", err)
	}

	if len(stmts) != 1 {
		t.Fatalf("Expected 1 statement, got %d", len(stmts))
	}

	// Count parameters
	paramCount := 0
	countAllParams(stmts[0].Raw.Stmt, &paramCount)

	expectedParams := 3 // category, limit, offset
	if paramCount != expectedParams {
		t.Errorf("Expected %d parameters, found %d", expectedParams, paramCount)
		t.Error("This query has 'category = ? AND is_active = TRUE' which should preserve the parameter")
	} else {
		t.Logf("✓ Correctly found %d parameters in query with AND clause", paramCount)
	}
}

// countAllParams is a generic parameter counter for any statement type
func countAllParams(node interface{}, count *int) {
	if node == nil {
		return
	}

	switch n := node.(type) {
	case *ast.ParamRef:
		*count++
	case *ast.SelectStmt:
		if n.WhereClause != nil {
			countAllParams(n.WhereClause, count)
		}
		if n.LimitCount != nil {
			countAllParams(n.LimitCount, count)
		}
		if n.LimitOffset != nil {
			countAllParams(n.LimitOffset, count)
		}
	case *ast.InsertStmt:
		if n.SelectStmt != nil {
			countAllParams(n.SelectStmt, count)
		}
	case *ast.UpdateStmt:
		if n.TargetList != nil {
			for _, item := range n.TargetList.Items {
				countAllParams(item, count)
			}
		}
		if n.WhereClause != nil {
			countAllParams(n.WhereClause, count)
		}
	case *ast.DeleteStmt:
		if n.WhereClause != nil {
			countAllParams(n.WhereClause, count)
		}
	case *ast.ResTarget:
		if n.Val != nil {
			countAllParams(n.Val, count)
		}
	case *ast.A_Expr:
		if n.Lexpr != nil {
			countAllParams(n.Lexpr, count)
		}
		if n.Rexpr != nil {
			countAllParams(n.Rexpr, count)
		}
	case *ast.BoolExpr:
		if n.Args != nil {
			for _, arg := range n.Args.Items {
				countAllParams(arg, count)
			}
		}
	}
}
