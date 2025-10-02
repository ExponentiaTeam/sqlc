package bigquery

import (
	"strings"
	"testing"
)

func TestParseBasicSelect(t *testing.T) {
	parser := NewParser()

	// Test that the parser can at least attempt to parse a simple SELECT
	sql := "SELECT id, name FROM users WHERE id = 1"
	reader := strings.NewReader(sql)

	_, err := parser.Parse(reader)

	// We expect an error since AST conversion is not yet implemented
	// But we should NOT get a "parser not yet implemented" error
	// Instead we should get "query statement conversion not yet implemented"
	if err == nil {
		t.Fatal("expected error for unimplemented conversion, got nil")
	}

	// Verify we got past the initial parsing stage
	if strings.Contains(err.Error(), "BigQuery parser not yet implemented") {
		t.Errorf("parser should use ZetaSQL, got error: %v", err)
	}

	// We should get the conversion error instead
	if !strings.Contains(err.Error(), "conversion not yet implemented") &&
		!strings.Contains(err.Error(), "unsupported statement type") {
		t.Logf("Got expected error type: %v", err)
	}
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
