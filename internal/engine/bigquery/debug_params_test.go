package bigquery_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/compiler"
	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/engine/bigquery"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/catalog"
)

func TestDebugInsertParams(t *testing.T) {
	// Create a minimal catalog with the users table
	c := catalog.New("bigquery")
	c.DefaultSchema = "sqlce2etest"

	// Add the users table - try WITHOUT schema prefix first
	err := c.CreateTable(catalog.Table{
		Rel: &ast.TableName{Name: "users"},
		Columns: []*catalog.Column{
			{Name: "id", Type: ast.TypeName{Name: "INT64"}, IsNotNull: true},
			{Name: "username", Type: ast.TypeName{Name: "STRING"}, IsNotNull: true},
			{Name: "email", Type: ast.TypeName{Name: "STRING"}, IsNotNull: true},
			{Name: "is_active", Type: ast.TypeName{Name: "BOOL"}, IsNotNull: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	sql := `-- name: CreateUser :exec
INSERT INTO sqlce2etest.users (id, username, email, is_active)
VALUES (?, ?, ?, ?);`

	comp := compiler.NewCompiler(c, nil, config.Config{Engine: "bigquery"})
	parser := bigquery.NewParser()
	stmts, err := parser.Parse(strings.NewReader(sql))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// Compile the query
	result, err := comp.Compile(stmts, config.SQL{})
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}

	if len(result.Queries) == 0 {
		t.Fatal("no queries returned")
	}

	query := result.Queries[0]
	fmt.Printf("\n=== Query: %s ===\n", query.Name)
	fmt.Printf("Command: %s\n", query.Cmd)
	fmt.Printf("Number of parameters: %d\n", len(query.Params))

	for i, param := range query.Params {
		fmt.Printf("\nParameter #%d:\n", i+1)
		fmt.Printf("  Number: %d\n", param.Number)
		if param.Column != nil {
			fmt.Printf("  Column.Name: %s\n", param.Column.Name)
			fmt.Printf("  Column.DataType: %s\n", param.Column.DataType)
			fmt.Printf("  Column.NotNull: %t\n", param.Column.NotNull)
			if param.Column.Table != nil {
				fmt.Printf("  Column.Table: %s.%s\n", param.Column.Table.Schema, param.Column.Table.Name)
			}
		} else {
			fmt.Printf("  Column: nil (THIS IS THE PROBLEM!)\n")
		}
	}

	if len(query.Params) != 4 {
		t.Errorf("Expected 4 parameters, got %d", len(query.Params))
	}

	for i, param := range query.Params {
		if param.Column == nil {
			t.Errorf("Parameter %d has nil Column - type inference will fail!", i+1)
		}
	}
}
