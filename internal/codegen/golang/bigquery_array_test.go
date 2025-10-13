//go:build bigquery

package golang

import (
	"testing"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// Test that ARRAY types are properly mapped to Go slice types
func TestBigQueryArrayTypes(t *testing.T) {
	tests := []struct {
		name         string
		typeName     string
		isArray      bool
		notNull      bool
		expectedType string
	}{
		{
			name:         "ARRAY<STRING> → []string",
			typeName:     "ARRAY<STRING>",
			isArray:      true,
			notNull:      false,
			expectedType: "[]string",
		},
		{
			name:         "ARRAY<INT64> → []int64",
			typeName:     "ARRAY<INT64>",
			isArray:      true,
			notNull:      false,
			expectedType: "[]int64",
		},
		{
			name:         "ARRAY<BOOL> → []bool",
			typeName:     "ARRAY<BOOL>",
			isArray:      true,
			notNull:      false,
			expectedType: "[]bool",
		},
		{
			name:         "ARRAY<FLOAT64> → []float64",
			typeName:     "ARRAY<FLOAT64>",
			isArray:      true,
			notNull:      false,
			expectedType: "[]float64",
		},
		{
			name:         "ARRAY<BYTES> → [][]byte",
			typeName:     "ARRAY<BYTES>",
			isArray:      true,
			notNull:      false,
			expectedType: "[][]byte",
		},
		{
			name:         "ARRAY<TIMESTAMP> → []time.Time",
			typeName:     "ARRAY<TIMESTAMP>",
			isArray:      true,
			notNull:      false,
			expectedType: "[]time.Time",
		},
		{
			name:         "ARRAY<DATE> → []time.Time",
			typeName:     "ARRAY<DATE>",
			isArray:      true,
			notNull:      false,
			expectedType: "[]time.Time",
		},
		{
			name:         "ARRAY<NUMERIC> → []string",
			typeName:     "ARRAY<NUMERIC>",
			isArray:      true,
			notNull:      false,
			expectedType: "[]string",
		},
		{
			name:         "Plain STRING → string (nullable)",
			typeName:     "STRING",
			isArray:      false,
			notNull:      false,
			expectedType: "sql.NullString",
		},
		{
			name:         "Plain INT64 → int64 (NOT NULL)",
			typeName:     "INT64",
			isArray:      false,
			notNull:      true,
			expectedType: "int64",
		},
		{
			name:         "JSON → json.RawMessage",
			typeName:     "JSON",
			isArray:      false,
			notNull:      false,
			expectedType: "json.RawMessage",
		},
		{
			name:         "JSON NOT NULL → json.RawMessage",
			typeName:     "JSON",
			isArray:      false,
			notNull:      true,
			expectedType: "json.RawMessage",
		},
	}

	req := &plugin.GenerateRequest{}
	options := &opts.Options{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := &plugin.Column{
				Name:    "test_column",
				IsArray: tt.isArray,
				NotNull: tt.notNull,
				Type: &plugin.Identifier{
					Name: tt.typeName,
				},
			}

			result := bigqueryType(req, options, col)

			if result != tt.expectedType {
				t.Errorf("Expected %q, got %q", tt.expectedType, result)
			}
		})
	}
}

// Test that ParseBigQueryArrayElementType correctly extracts element types
func TestParseBigQueryArrayElementType(t *testing.T) {
	tests := []struct {
		name        string
		typeName    string
		wantElement string
		wantErr     bool
	}{
		{
			name:        "ARRAY<STRING>",
			typeName:    "ARRAY<STRING>",
			wantElement: "STRING",
			wantErr:     false,
		},
		{
			name:        "ARRAY<INT64>",
			typeName:    "ARRAY<INT64>",
			wantElement: "INT64",
			wantErr:     false,
		},
		{
			name:        "ARRAY<STRUCT<name STRING, age INT64>>",
			typeName:    "ARRAY<STRUCT<name STRING, age INT64>>",
			wantElement: "STRUCT<name STRING, age INT64>",
			wantErr:     false,
		},
		{
			name:        "ARRAY<ARRAY<INT64>> (nested arrays)",
			typeName:    "ARRAY<ARRAY<INT64>>",
			wantElement: "ARRAY<INT64>",
			wantErr:     false,
		},
		{
			name:     "Invalid: plain ARRAY",
			typeName: "ARRAY",
			wantErr:  true,
		},
		{
			name:     "Invalid: STRING",
			typeName: "STRING",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBigQueryArrayElementType(tt.typeName)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if got != tt.wantElement {
				t.Errorf("Expected %q, got %q", tt.wantElement, got)
			}
		})
	}
}
