//go:build bigquery

package bigquery

import (
	"strings"
	"testing"
)

func TestParseBasicSelect(t *testing.T) {
	parser := NewParser()

	// Test that the parser successfully parses a simple SELECT
	sql := "SELECT id, name FROM users WHERE id = 1"
	reader := strings.NewReader(sql)

	stmts, err := parser.Parse(reader)

	// Parsing should now succeed since conversion is implemented
	if err != nil {
		t.Fatalf("expected successful parse, got error: %v", err)
	}

	if len(stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(stmts))
	}

	// Verify we got a valid statement
	if stmts[0].Raw == nil {
		t.Fatal("expected valid RawStmt, got nil")
	}

	t.Logf("✓ Successfully parsed basic SELECT statement")
}

func TestParseInvalidSQL(t *testing.T) {
	parser := NewParser()

	// Test that invalid SQL returns a parse error
	sql := "SELECT FROM WHERE"
	reader := strings.NewReader(sql)

	_, err := parser.Parse(reader)

	if err == nil {
		t.Fatal("expected parse error for invalid SQL, got nil")
	}

	// Should get a parse error
	if !strings.Contains(err.Error(), "parse error") {
		t.Logf("Got error: %v", err)
	}
}

func TestCommentSyntax(t *testing.T) {
	parser := NewParser()
	syntax := parser.CommentSyntax()

	// GoogleSQL supports all three comment styles
	if !syntax.Dash {
		t.Error("GoogleSQL should support -- comments")
	}
	if !syntax.SlashStar {
		t.Error("GoogleSQL should support /* */ comments")
	}
	if !syntax.Hash {
		t.Error("GoogleSQL should support # comments")
	}
}
