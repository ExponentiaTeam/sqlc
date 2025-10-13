//go:build bigquery

package bigquery

import (
	"testing"

	"github.com/goccy/go-zetasql"
)

func TestZetaSQLReturnValues(t *testing.T) {
	sql := "SELECT user_id FROM lorweb_internal_users;"
	t.Logf("Testing SQL: %s", sql)

	loc := zetasql.NewParseResumeLocation(sql)

	// Call ParseNextStatement ONCE and check all return values
	zetaNode, atEndOfInput, err := zetasql.ParseNextStatement(loc, nil)

	t.Logf("Return values:")
	t.Logf("  zetaNode: %v (type: %T)", zetaNode, zetaNode)
	t.Logf("  atEndOfInput: %v", atEndOfInput)
	t.Logf("  err: %v", err)

	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if zetaNode == nil {
		t.Error("zetaNode is nil - this is the problem!")
	} else {
		t.Logf("✓ Successfully got a statement node")
	}

	if !atEndOfInput {
		t.Error("Expected atEndOfInput to be true after single statement")
	}
}

func TestZetaSQLWithoutSemicolon(t *testing.T) {
	sql := "SELECT user_id FROM lorweb_internal_users"
	t.Logf("Testing SQL (no semicolon): %s", sql)

	loc := zetasql.NewParseResumeLocation(sql)
	zetaNode, atEndOfInput, err := zetasql.ParseNextStatement(loc, nil)

	t.Logf("Return values:")
	t.Logf("  zetaNode: %v (type: %T)", zetaNode, zetaNode)
	t.Logf("  atEndOfInput: %v", atEndOfInput)
	t.Logf("  err: %v", err)

	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	if zetaNode == nil {
		t.Error("zetaNode is nil")
	}
}
