//go:build bigquery

package golang

import (
	"testing"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// Test that NUMERIC and BIGNUMERIC types are properly mapped to *big.Rat
func TestBigQueryNumericTypes(t *testing.T) {
	tests := []struct {
		name         string
		typeName     string
		notNull      bool
		expectedType string
	}{
		{
			name:         "NUMERIC NOT NULL → *big.Rat",
			typeName:     "NUMERIC",
			notNull:      true,
			expectedType: "*big.Rat",
		},
		{
			name:         "NUMERIC NULL → *big.Rat",
			typeName:     "NUMERIC",
			notNull:      false,
			expectedType: "*big.Rat",
		},
		{
			name:         "DECIMAL NOT NULL → *big.Rat",
			typeName:     "DECIMAL",
			notNull:      true,
			expectedType: "*big.Rat",
		},
		{
			name:         "DECIMAL NULL → *big.Rat",
			typeName:     "DECIMAL",
			notNull:      false,
			expectedType: "*big.Rat",
		},
		{
			name:         "BIGNUMERIC NOT NULL → *big.Rat",
			typeName:     "BIGNUMERIC",
			notNull:      true,
			expectedType: "*big.Rat",
		},
		{
			name:         "BIGNUMERIC NULL → *big.Rat",
			typeName:     "BIGNUMERIC",
			notNull:      false,
			expectedType: "*big.Rat",
		},
		{
			name:         "BIGDECIMAL NOT NULL → *big.Rat",
			typeName:     "BIGDECIMAL",
			notNull:      true,
			expectedType: "*big.Rat",
		},
		{
			name:         "BIGDECIMAL NULL → *big.Rat",
			typeName:     "BIGDECIMAL",
			notNull:      false,
			expectedType: "*big.Rat",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &plugin.GenerateRequest{}
			options := &opts.Options{}
			col := &plugin.Column{
				Type:    &plugin.Identifier{Name: tt.typeName},
				NotNull: tt.notNull,
				IsArray: false,
			}

			result := bigqueryType(req, options, col)
			if result != tt.expectedType {
				t.Errorf("Expected %s for %s (notNull=%v), got %s", tt.expectedType, tt.typeName, tt.notNull, result)
			}
		})
	}
}

// Test that ARRAY<NUMERIC> types work correctly
func TestBigQueryNumericArrayTypes(t *testing.T) {
	tests := []struct {
		name         string
		typeName     string
		isArray      bool
		expectedType string
	}{
		{
			name:         "ARRAY<NUMERIC> → []*big.Rat",
			typeName:     "ARRAY<NUMERIC>",
			isArray:      true,
			expectedType: "[]*big.Rat",
		},
		{
			name:         "ARRAY<BIGNUMERIC> → []*big.Rat",
			typeName:     "ARRAY<BIGNUMERIC>",
			isArray:      true,
			expectedType: "[]*big.Rat",
		},
		{
			name:         "ARRAY<DECIMAL> → []*big.Rat",
			typeName:     "ARRAY<DECIMAL>",
			isArray:      true,
			expectedType: "[]*big.Rat",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &plugin.GenerateRequest{}
			options := &opts.Options{}
			col := &plugin.Column{
				Type:    &plugin.Identifier{Name: tt.typeName},
				NotNull: false,
				IsArray: tt.isArray,
			}

			result := bigqueryType(req, options, col)
			if result != tt.expectedType {
				t.Errorf("Expected %s for %s, got %s", tt.expectedType, tt.typeName, result)
			}
		})
	}
}
