//go:build bigquery

package bigquery

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
)

func TestParameterExtraction(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantCount int
	}{
		{
			name:      "INSERT with 4 params",
			sql:       "INSERT INTO users (id, username, email, is_active) VALUES (?, ?, ?, ?)",
			wantCount: 4,
		},
		{
			name:      "SELECT with 1 param",
			sql:       "SELECT * FROM users WHERE id = ?",
			wantCount: 1,
		},
		{
			name:      "UPDATE with 3 params",
			sql:       "UPDATE users SET username = ?, email = ? WHERE id = ?",
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewParser()
			reader := strings.NewReader(tt.sql)

			stmts, err := parser.Parse(reader)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}

			if len(stmts) != 1 {
				t.Fatalf("expected 1 statement, got %d", len(stmts))
			}

			// Count ParamRef nodes
			paramCount := 0
			astutils.Walk(astutils.VisitorFunc(func(node ast.Node) {
				if _, ok := node.(*ast.ParamRef); ok {
					paramCount++
				}
			}), stmts[0].Raw)

			t.Logf("Found %d parameters in SQL: %s", paramCount, tt.sql)

			if paramCount != tt.wantCount {
				t.Errorf("expected %d parameters, got %d", tt.wantCount, paramCount)
			}
		})
	}
}
