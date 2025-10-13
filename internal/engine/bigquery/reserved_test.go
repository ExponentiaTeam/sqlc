//go:build bigquery

package bigquery

import (
	"testing"
)

func TestIsReservedKeyword(t *testing.T) {
	p := NewParser()

	tests := []struct {
		name    string
		keyword string
		want    bool
	}{
		// Reserved keywords (should return true)
		{"SELECT", "SELECT", true},
		{"select lowercase", "select", true},
		{"FROM", "FROM", true},
		{"WHERE", "WHERE", true},
		{"JOIN", "JOIN", true},
		{"AND", "AND", true},
		{"OR", "OR", true},
		{"NOT", "NOT", true},
		{"IN", "IN", true},
		{"AS", "AS", true},
		{"ON", "ON", true},
		{"TRUE", "TRUE", true},
		{"FALSE", "FALSE", true},
		{"NULL", "NULL", true},
		{"ARRAY", "ARRAY", true},
		{"STRUCT", "STRUCT", true},
		{"GROUP", "GROUP", true},
		{"ORDER", "ORDER", true},
		{"BY", "BY", true},
		{"HAVING", "HAVING", true},
		{"LIMIT", "LIMIT", true},
		{"OFFSET", "OFFSET", true},
		{"UNION", "UNION", true},
		{"INTERSECT", "INTERSECT", true},
		{"EXCEPT", "EXCEPT", true},
		{"DISTINCT", "DISTINCT", true},
		{"WINDOW", "WINDOW", true},
		{"PARTITION", "PARTITION", true},
		{"OVER", "OVER", true},
		{"CASE", "CASE", true},
		{"WHEN", "WHEN", true},
		{"THEN", "THEN", true},
		{"ELSE", "ELSE", true},
		{"END", "END", true},
		{"CAST", "CAST", true},
		{"CREATE", "CREATE", true},
		{"INSERT", "INSERT", true},
		{"UPDATE", "UPDATE", true},
		{"DELETE", "DELETE", true},
		{"MERGE", "MERGE", true},
		{"IF", "IF", true},
		{"EXISTS", "EXISTS", true},
		{"BETWEEN", "BETWEEN", true},
		{"LIKE", "LIKE", true},
		{"IS", "IS", true},

		// BigQuery-specific reserved keywords
		{"UNNEST", "UNNEST", true},
		{"QUALIFY", "QUALIFY", true},
		{"PROTO", "PROTO", true},
		{"ENUM", "ENUM", true},
		{"HASH", "HASH", true},
		{"WITHIN", "WITHIN", true},
		{"ASSERT_ROWS_MODIFIED", "ASSERT_ROWS_MODIFIED", true},

		// Non-reserved keywords (should return false)
		{"table_name", "users", false},
		{"column_name", "id", false},
		{"function_name", "COUNT", false},
		{"type_name", "INT64", false},
		{"custom_name", "my_table", false},
		{"with_underscore", "my_column_name", false},
		{"CamelCase", "MyTable", false},
		{"with_numbers", "table123", false},

		// Edge cases
		{"empty string", "", false},
		{"single char", "x", false},
		{"mixed case reserved", "SeLeCt", true},
		{"ALL CAPS non-reserved", "MYTABLE", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.IsReservedKeyword(tt.keyword); got != tt.want {
				t.Errorf("IsReservedKeyword(%q) = %v, want %v", tt.keyword, got, tt.want)
			}
		})
	}
}

func TestReservedKeywordCaseInsensitive(t *testing.T) {
	p := NewParser()

	// Test that reserved keywords are case-insensitive
	keywords := []string{"SELECT", "FROM", "WHERE", "JOIN", "ARRAY", "STRUCT"}

	for _, keyword := range keywords {
		variations := []string{
			keyword,              // UPPERCASE
			toLower(keyword),     // lowercase
			toMixedCase(keyword), // MiXeDcAsE
		}

		for _, variation := range variations {
			if !p.IsReservedKeyword(variation) {
				t.Errorf("IsReservedKeyword(%q) returned false, expected true (case-insensitive)", variation)
			}
		}
	}
}

func TestAllBigQueryReservedKeywords(t *testing.T) {
	p := NewParser()

	// Complete list of BigQuery/GoogleSQL reserved keywords
	// Reference: https://cloud.google.com/bigquery/docs/reference/standard-sql/lexical#reserved_keywords
	allReservedKeywords := []string{
		"ALL", "AND", "ANY", "ARRAY", "AS", "ASC", "ASSERT_ROWS_MODIFIED", "AT",
		"BETWEEN", "BY",
		"CASE", "CAST", "COLLATE", "CONTAINS", "CREATE", "CROSS", "CUBE", "CURRENT",
		"DEFAULT", "DEFINE", "DESC", "DISTINCT",
		"ELSE", "END", "ENUM", "ESCAPE", "EXCEPT", "EXCLUDE", "EXISTS", "EXTRACT",
		"FALSE", "FETCH", "FOLLOWING", "FOR", "FROM", "FULL",
		"GROUP", "GROUPING", "GROUPS",
		"HASH", "HAVING",
		"IF", "IGNORE", "IN", "INNER", "INTERSECT", "INTERVAL", "INTO", "IS",
		"JOIN",
		"LATERAL", "LEFT", "LIKE", "LIMIT", "LOOKUP",
		"MERGE",
		"NATURAL", "NEW", "NO", "NOT", "NULL", "NULLS",
		"OF", "ON", "OR", "ORDER", "OUTER", "OVER",
		"PARTITION", "PRECEDING", "PROTO",
		"QUALIFY",
		"RANGE", "RECURSIVE", "RESPECT", "RIGHT", "ROLLUP", "ROWS",
		"SELECT", "SET", "SOME", "STRUCT",
		"TABLESAMPLE", "THEN", "TO", "TREAT", "TRUE",
		"UNBOUNDED", "UNION", "UNNEST", "USING",
		"WHEN", "WHERE", "WINDOW", "WITH", "WITHIN",
	}

	for _, keyword := range allReservedKeywords {
		if !p.IsReservedKeyword(keyword) {
			t.Errorf("IsReservedKeyword(%q) returned false, expected true", keyword)
		}
	}
}

// Helper function to convert string to lowercase
func toLower(s string) string {
	result := make([]rune, len(s))
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			result[i] = r + 32
		} else {
			result[i] = r
		}
	}
	return string(result)
}

// Helper function to create mixed case string
func toMixedCase(s string) string {
	result := make([]rune, len(s))
	for i, r := range s {
		if i%2 == 0 {
			if r >= 'a' && r <= 'z' {
				result[i] = r - 32
			} else {
				result[i] = r
			}
		} else {
			if r >= 'A' && r <= 'Z' {
				result[i] = r + 32
			} else {
				result[i] = r
			}
		}
	}
	return string(result)
}
