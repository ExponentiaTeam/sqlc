//go:build bigquery

package bigquery

import (
	"testing"

	"github.com/goccy/go-zetasql"
)

func TestZetaSQLDirectly(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			name: "Simple SELECT",
			sql:  "SELECT user_id FROM lorweb_internal_users;",
		},
		{
			name: "SELECT with comment above",
			sql: `-- name: GetUsers :many
SELECT user_id FROM lorweb_internal_users;`,
		},
		{
			name: "SELECT with comment and newline",
			sql: `-- name: GetUsers :many

SELECT user_id FROM lorweb_internal_users;`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Logf("Testing SQL:\n%s\n---", tt.sql)

			loc := zetasql.NewParseResumeLocation(tt.sql)
			statementCount := 0

			for {
				zetaNode, atEndOfInput, err := zetasql.ParseNextStatement(loc, nil)

				if err != nil {
					t.Logf("Parse error: %v", err)
					break
				}

				// Process the statement BEFORE checking atEndOfInput
				if zetaNode != nil {
					statementCount++
					t.Logf("Found statement %d: type=%T", statementCount, zetaNode)
				}

				// Check for end of input AFTER processing
				if atEndOfInput {
					t.Logf("Reached end of input")
					break
				}
			}

			t.Logf("Total statements parsed: %d", statementCount)

			if statementCount == 0 {
				t.Error("Expected at least 1 statement, got 0")
			}
		})
	}
}
