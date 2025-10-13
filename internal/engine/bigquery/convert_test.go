//go:build bigquery

package bigquery

import (
	"testing"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func TestConvertBigQueryType(t *testing.T) {
	tests := []struct {
		name     string
		typeName string
		want     string
		wantErr  bool
	}{
		// Integer types
		{"INT64", "INT64", "INT64", false},
		{"INTEGER alias", "INTEGER", "INT64", false},
		{"INT alias", "INT", "INT64", false},
		{"SMALLINT alias", "SMALLINT", "INT64", false},
		{"BIGINT alias", "BIGINT", "INT64", false},

		// Floating point
		{"FLOAT64", "FLOAT64", "FLOAT64", false},
		{"FLOAT alias", "FLOAT", "FLOAT64", false},

		// Numeric types
		{"NUMERIC", "NUMERIC", "NUMERIC", false},
		{"DECIMAL alias", "DECIMAL", "NUMERIC", false},
		{"BIGNUMERIC", "BIGNUMERIC", "BIGNUMERIC", false},
		{"BIGDECIMAL alias", "BIGDECIMAL", "BIGNUMERIC", false},

		// Boolean
		{"BOOL", "BOOL", "BOOL", false},
		{"BOOLEAN alias", "BOOLEAN", "BOOL", false},

		// String and bytes
		{"STRING", "STRING", "STRING", false},
		{"BYTES", "BYTES", "BYTES", false},

		// Date and time
		{"DATE", "DATE", "DATE", false},
		{"DATETIME", "DATETIME", "DATETIME", false},
		{"TIME", "TIME", "TIME", false},
		{"TIMESTAMP", "TIMESTAMP", "TIMESTAMP", false},
		{"INTERVAL", "INTERVAL", "INTERVAL", false},

		// Special types
		{"GEOGRAPHY", "GEOGRAPHY", "GEOGRAPHY", false},
		{"JSON", "JSON", "JSON", false},

		// Complex types (basic check)
		{"ARRAY", "ARRAY", "ARRAY", false},
		{"STRUCT", "STRUCT", "STRUCT", false},

		// Unknown type
		{"unknown", "UNKNOWN_TYPE", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertBigQueryType(tt.typeName)
			if (err != nil) != tt.wantErr {
				t.Errorf("ConvertBigQueryType() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Name != tt.want {
				t.Errorf("ConvertBigQueryType() = %v, want %v", got.Name, tt.want)
			}
		})
	}
}

func TestIsArrayType(t *testing.T) {
	tests := []struct {
		name     string
		typeName *ast.TypeName
		want     bool
	}{
		{
			name:     "nil type",
			typeName: nil,
			want:     false,
		},
		{
			name:     "array type by name",
			typeName: &ast.TypeName{Name: "ARRAY"},
			want:     true,
		},
		{
			name:     "ARRAY type name",
			typeName: &ast.TypeName{Name: "ARRAY"},
			want:     true,
		},
		{
			name:     "regular type",
			typeName: &ast.TypeName{Name: "STRING"},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsArrayType(tt.typeName); got != tt.want {
				t.Errorf("IsArrayType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsStructType(t *testing.T) {
	tests := []struct {
		name     string
		typeName *ast.TypeName
		want     bool
	}{
		{
			name:     "nil type",
			typeName: nil,
			want:     false,
		},
		{
			name:     "STRUCT type",
			typeName: &ast.TypeName{Name: "STRUCT"},
			want:     true,
		},
		{
			name:     "regular type",
			typeName: &ast.TypeName{Name: "STRING"},
			want:     false,
		},
		{
			name:     "ARRAY type",
			typeName: &ast.TypeName{Name: "ARRAY"},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsStructType(tt.typeName); got != tt.want {
				t.Errorf("IsStructType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetBaseType(t *testing.T) {
	tests := []struct {
		name         string
		fullTypeName string
		want         string
	}{
		{"plain type", "INT64", "INT64"},
		{"parameterized type", "STRING(100)", "STRING"},
		{"array type", "ARRAY<INT64>", "ARRAY"},
		{"struct type", "STRUCT<x INT64, y STRING>", "STRUCT"},
		{"numeric with precision", "NUMERIC(10,2)", "NUMERIC"},
		{"no parameters", "BOOL", "BOOL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetBaseType(tt.fullTypeName); got != tt.want {
				t.Errorf("GetBaseType() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TODO: TestParseBigQueryArrayElementType - Commented out pending full ARRAY type implementation
// This requires the parser to be fully implemented to properly parse ARRAY<element_type> syntax
// func TestParseBigQueryArrayElementType(t *testing.T) {
// 	tests := []struct {
// 		name     string
// 		typeName string
// 		want     string
// 		wantErr  bool
// 	}{
// 		{"simple array", "ARRAY<INT64>", "INT64", false},
// 		{"array of string", "ARRAY<STRING>", "STRING", false},
// 		{"nested array", "ARRAY<ARRAY<INT64>>", "ARRAY<INT64>", false},
// 		{"array of struct", "ARRAY<STRUCT<x INT64>>", "STRUCT<x INT64>", false},
// 		{"invalid format", "INT64", "", true},
// 		{"missing bracket", "ARRAY<INT64", "", true},
// 		{"empty array", "ARRAY<>", "", false},
// 	}
//
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got, err := ParseBigQueryArrayElementType(tt.typeName)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("ParseBigQueryArrayElementType() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if !tt.wantErr && got != tt.want {
// 				t.Errorf("ParseBigQueryArrayElementType() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

func TestBigQueryTypeMapping(t *testing.T) {
	// Test that all expected types are in the mapping
	expectedTypes := []string{
		"INT64", "INTEGER", "INT", "SMALLINT", "BIGINT",
		"FLOAT64", "FLOAT",
		"NUMERIC", "DECIMAL", "BIGNUMERIC", "BIGDECIMAL",
		"BOOL", "BOOLEAN",
		"STRING", "BYTES",
		"DATE", "DATETIME", "TIME", "TIMESTAMP",
		"GEOGRAPHY", "JSON", "INTERVAL",
	}

	for _, typeName := range expectedTypes {
		if _, ok := BigQueryTypeMapping[typeName]; !ok {
			t.Errorf("type %s not found in BigQueryTypeMapping", typeName)
		}
	}
}
