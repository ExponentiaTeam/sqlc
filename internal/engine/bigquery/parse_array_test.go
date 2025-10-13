//go:build bigquery

package bigquery

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func TestParseArrayColumn(t *testing.T) {
	parser := NewParser()

	sql := `CREATE TABLE test.products (
		id INT64,
		tags ARRAY<STRING>,
		scores ARRAY<INT64>
	)`

	stmts, err := parser.Parse(strings.NewReader(sql))
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if len(stmts) != 1 {
		t.Fatalf("Expected 1 statement, got %d", len(stmts))
	}

	createTableStmt, ok := stmts[0].Raw.Stmt.(*ast.CreateTableStmt)
	if !ok {
		t.Fatalf("Expected CreateTableStmt, got %T", stmts[0].Raw.Stmt)
	}

	// Check columns
	if len(createTableStmt.Cols) != 3 {
		t.Fatalf("Expected 3 columns, got %d", len(createTableStmt.Cols))
	}

	// Check id column (not an array)
	idCol := createTableStmt.Cols[0]
	if idCol.Colname != "id" {
		t.Errorf("Expected column name 'id', got '%s'", idCol.Colname)
	}
	if idCol.TypeName.Name != "INT64" {
		t.Errorf("Expected type 'INT64', got '%s'", idCol.TypeName.Name)
	}
	if idCol.IsArray {
		t.Errorf("Expected IsArray=false for id column, got true")
	}

	// Check tags column (ARRAY<STRING>)
	tagsCol := createTableStmt.Cols[1]
	if tagsCol.Colname != "tags" {
		t.Errorf("Expected column name 'tags', got '%s'", tagsCol.Colname)
	}
	t.Logf("tags column: TypeName='%s', IsArray=%v, TypeName=%#v", tagsCol.TypeName.Name, tagsCol.IsArray, tagsCol.TypeName)

	if tagsCol.TypeName.Name != "ARRAY<STRING>" {
		t.Errorf("Expected type 'ARRAY<STRING>', got '%s'", tagsCol.TypeName.Name)
	}
	if !tagsCol.IsArray {
		t.Errorf("Expected IsArray=true for tags column, got false")
	}

	// Check scores column (ARRAY<INT64>)
	scoresCol := createTableStmt.Cols[2]
	if scoresCol.Colname != "scores" {
		t.Errorf("Expected column name 'scores', got '%s'", scoresCol.Colname)
	}
	t.Logf("scores column: TypeName='%s', IsArray=%v", scoresCol.TypeName.Name, scoresCol.IsArray)

	if scoresCol.TypeName.Name != "ARRAY<INT64>" {
		t.Errorf("Expected type 'ARRAY<INT64>', got '%s'", scoresCol.TypeName.Name)
	}
	if !scoresCol.IsArray {
		t.Errorf("Expected IsArray=true for scores column, got false")
	}
}
