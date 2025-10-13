//go:build bigquery

package bigquery

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
)

func TestInsertParameterStructure(t *testing.T) {
	sql := "INSERT INTO users (id, username, email, is_active) VALUES (?, ?, ?, ?)"

	parser := NewParser()
	stmts, err := parser.Parse(strings.NewReader(sql))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}

	// Check the structure
	insertStmt, ok := stmts[0].Raw.Stmt.(*ast.InsertStmt)
	if !ok {
		t.Fatalf("expected InsertStmt, got %T", stmts[0].Raw.Stmt)
	}

	t.Logf("InsertStmt.Relation: %+v", insertStmt.Relation)
	t.Logf("InsertStmt.Cols: %+v", insertStmt.Cols)
	t.Logf("InsertStmt.SelectStmt: %T", insertStmt.SelectStmt)

	// Check columns
	if insertStmt.Cols == nil {
		t.Fatal("Cols is nil!")
	}
	t.Logf("Number of columns: %d", len(insertStmt.Cols.Items))
	for i, col := range insertStmt.Cols.Items {
		if rt, ok := col.(*ast.ResTarget); ok {
			t.Logf("  Column %d: %s", i, *rt.Name)
		}
	}

	// Check SelectStmt structure
	selectStmt, ok := insertStmt.SelectStmt.(*ast.SelectStmt)
	if !ok {
		t.Fatalf("SelectStmt is %T, expected *ast.SelectStmt", insertStmt.SelectStmt)
	}

	t.Logf("SelectStmt.ValuesLists: %+v", selectStmt.ValuesLists)
	if selectStmt.ValuesLists == nil {
		t.Fatal("ValuesLists is nil!")
	}

	t.Logf("Number of value lists: %d", len(selectStmt.ValuesLists.Items))
	for i, vlist := range selectStmt.ValuesLists.Items {
		if list, ok := vlist.(*ast.List); ok {
			t.Logf("  Values row %d has %d items", i, len(list.Items))
			for j, item := range list.Items {
				if param, ok := item.(*ast.ParamRef); ok {
					t.Logf("    Item %d: ParamRef (Number=%d, Location=%d)", j, param.Number, param.Location)
				} else {
					t.Logf("    Item %d: %T", j, item)
				}
			}
		}
	}

	// Count ParamRefs
	paramCount := 0
	astutils.Walk(astutils.VisitorFunc(func(node ast.Node) {
		if _, ok := node.(*ast.ParamRef); ok {
			paramCount++
		}
	}), insertStmt)

	t.Logf("Total ParamRefs found: %d", paramCount)

	if paramCount != 4 {
		t.Errorf("Expected 4 parameters, found %d", paramCount)
	}
}
