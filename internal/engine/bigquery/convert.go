package bigquery

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// BigQueryTypeMapping maps BigQuery/GoogleSQL types to internal AST types
// Reference: https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types
var BigQueryTypeMapping = map[string]string{
	// Numeric types
	"INT64":      "INT64",
	"INTEGER":    "INT64", // Alias for INT64
	"INT":        "INT64", // Alias for INT64
	"SMALLINT":   "INT64", // Alias for INT64
	"BIGINT":     "INT64", // Alias for INT64
	"TINYINT":    "INT64", // Alias for INT64
	"BYTEINT":    "INT64", // Alias for INT64
	"NUMERIC":    "NUMERIC",
	"DECIMAL":    "NUMERIC", // Alias for NUMERIC
	"BIGNUMERIC": "BIGNUMERIC",
	"BIGDECIMAL": "BIGNUMERIC", // Alias for BIGNUMERIC
	"FLOAT64":    "FLOAT64",
	"FLOAT":      "FLOAT64", // Alias for FLOAT64

	// Boolean
	"BOOL":    "BOOL",
	"BOOLEAN": "BOOL", // Alias for BOOL

	// String types
	"STRING": "STRING",
	"BYTES":  "BYTES",

	// Date and time types
	"DATE":      "DATE",
	"DATETIME":  "DATETIME",
	"TIME":      "TIME",
	"TIMESTAMP": "TIMESTAMP",

	// Geography
	"GEOGRAPHY": "GEOGRAPHY",

	// JSON
	"JSON": "JSON",

	// INTERVAL
	"INTERVAL": "INTERVAL",
}

// ConvertBigQueryType converts a BigQuery type name to an internal type representation
func ConvertBigQueryType(typeName string) (*ast.TypeName, error) {
	// Check if it's a known type
	if internalType, ok := BigQueryTypeMapping[typeName]; ok {
		return &ast.TypeName{
			Name: internalType,
		}, nil
	}

	// Check for ARRAY types
	// Arrays are declared as ARRAY<TYPE> or just ARRAY
	if typeName == "ARRAY" || (len(typeName) > 5 && typeName[:5] == "ARRAY") {
		return &ast.TypeName{
			Name: "ARRAY",
			// TODO: Parse the element type from ARRAY<TYPE> and store properly
			// Note: Array handling will need to be implemented when parser is ready
		}, nil
	}

	// Check for STRUCT types
	// Structs are declared as STRUCT<field1 TYPE1, field2 TYPE2, ...> or just STRUCT
	if typeName == "STRUCT" || (len(typeName) > 6 && typeName[:6] == "STRUCT") {
		return &ast.TypeName{
			Name: "STRUCT",
			// TODO: Parse struct fields
		}, nil
	}

	// Check for parameterized types like STRING(100)
	// For now, just return the base type
	// TODO: Parse and store the parameter

	return nil, fmt.Errorf("unknown BigQuery type: %s", typeName)
}

// IsArrayType checks if a type is an ARRAY type
func IsArrayType(typeName *ast.TypeName) bool {
	return typeName != nil && typeName.Name == "ARRAY"
}

// IsStructType checks if a type is a STRUCT type
func IsStructType(typeName *ast.TypeName) bool {
	return typeName != nil && typeName.Name == "STRUCT"
}

// GetBaseType returns the base type name without parameters
// For example, STRING(100) returns "STRING", ARRAY<INT64> returns "ARRAY"
func GetBaseType(fullTypeName string) string {
	// Simple implementation - just find the first < or (
	for i, ch := range fullTypeName {
		if ch == '<' || ch == '(' {
			return fullTypeName[:i]
		}
	}
	return fullTypeName
}

// TODO: Add conversion functions for:
// - Converting BigQuery parser nodes to AST nodes (once parser is implemented)
// - Handling STRUCT field definitions
// - Handling ARRAY element types
// - Handling parameterized types (STRING(N), NUMERIC(P, S), etc.)
