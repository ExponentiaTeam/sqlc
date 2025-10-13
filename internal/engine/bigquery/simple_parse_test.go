//go:build bigquery

package bigquery

import (
	"strings"
	"testing"
)

func TestParseSimpleSelectWithComment(t *testing.T) {
	parser := NewParser()

	// Test parsing a simple query with sqlc comment annotation
	sql := `-- name: GetUsers :many
SELECT user_id FROM lorweb_internal_users;`

	reader := strings.NewReader(sql)
	stmts, err := parser.Parse(reader)

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(stmts) == 0 {
		t.Fatal("Expected at least 1 statement, got 0")
	}

	t.Logf("✓ Successfully parsed %d statement(s)", len(stmts))
	for i, stmt := range stmts {
		t.Logf("Statement %d: %+v", i, stmt)
	}
}

func TestParseSelectWithoutComment(t *testing.T) {
	parser := NewParser()

	// Test parsing just the SQL without sqlc annotation
	sql := `SELECT user_id FROM lorweb_internal_users;`

	reader := strings.NewReader(sql)
	stmts, err := parser.Parse(reader)

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(stmts) == 0 {
		t.Fatal("Expected at least 1 statement, got 0")
	}

	t.Logf("✓ Successfully parsed %d statement(s)", len(stmts))
}

func TestParseSelectWithQualifiedTable(t *testing.T) {
	parser := NewParser()

	// Test with dataset.table format
	sql := `SELECT user_id FROM stg_LORWEB.lorweb_internal_users;`

	reader := strings.NewReader(sql)
	stmts, err := parser.Parse(reader)

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(stmts) == 0 {
		t.Fatal("Expected at least 1 statement, got 0")
	}

	t.Logf("✓ Successfully parsed qualified table reference")
}

func TestParseSelectWithFullyQualifiedTable(t *testing.T) {
	parser := NewParser()

	// Test with project.dataset.table format with backticks
	sql := "SELECT user_id FROM `loe-em-prj-tst-01-02-dev.stg_LORWEB.lorweb_internal_users`;"

	reader := strings.NewReader(sql)
	stmts, err := parser.Parse(reader)

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(stmts) == 0 {
		t.Fatal("Expected at least 1 statement, got 0")
	}

	t.Logf("✓ Successfully parsed fully qualified table reference")
}
