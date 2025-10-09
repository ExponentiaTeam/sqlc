package bigquery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
)

func TestInsertParentType(t *testing.T) {
	sql := "INSERT INTO users (id, username, email, is_active) VALUES (?, ?, ?, ?)"

	parser := NewParser()
	stmts, err := parser.Parse(strings.NewReader(sql))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	insertStmt, ok := stmts[0].Raw.(*ast.InsertStmt)
	if !ok {
		t.Fatalf("expected InsertStmt, got %T", stmts[0].Raw)
	}

	fmt.Printf("\n=== INSERT Statement Analysis ===\n")
	fmt.Printf("Number of columns: %d\n", len(insertStmt.Cols.Items))

	for i, col := range insertStmt.Cols.Items {
		fmt.Printf("\nColumn %d:\n", i)
		fmt.Printf("  Type: %T\n", col)
		if rt, ok := col.(*ast.ResTarget); ok {
			if rt.Name != nil {
				fmt.Printf("  Name: %s\n", *rt.Name)
			} else {
				fmt.Printf("  Name: nil\n")
			}
		}
	}

	// Check ValuesLists
	selectStmt, ok := insertStmt.SelectStmt.(*ast.SelectStmt)
	if !ok {
		t.Fatalf("SelectStmt is %T", insertStmt.SelectStmt)
	}

	if selectStmt.ValuesLists == nil {
		t.Fatal("ValuesLists is nil")
	}

	fmt.Printf("\n=== VALUES List ===\n")
	for i, vlist := range selectStmt.ValuesLists.Items {
		if list, ok := vlist.(*ast.List); ok {
			fmt.Printf("\nRow %d has %d values\n", i, len(list.Items))
			for j, item := range list.Items {
				fmt.Printf("  Value %d: %T\n", j, item)
			}
		}
	}

	// Now simulate what find_params does
	fmt.Printf("\n=== Simulating find_params logic ===\n")
	for _, item := range selectStmt.ValuesLists.Items {
		vl, ok := item.(*ast.List)
		if !ok {
			continue
		}
		for i, v := range vl.Items {
			ref, ok := v.(*ast.ParamRef)
			if !ok {
				continue
			}
			fmt.Printf("\nParameter %d:\n", i)
			fmt.Printf("  ParamRef.Number: %d\n", ref.Number)
			fmt.Printf("  ParamRef.Location: %d\n", ref.Location)

			if i < len(insertStmt.Cols.Items) {
				parent := insertStmt.Cols.Items[i]
				fmt.Printf("  Parent type: %T\n", parent)
				if rt, ok := parent.(*ast.ResTarget); ok {
					if rt.Name != nil {
						fmt.Printf("  Parent name: %s\n", *rt.Name)
					} else {
						fmt.Printf("  Parent name: nil\n")
					}
				}
			}
		}
	}
}
