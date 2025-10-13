//go:build bigquery

package golang

import (
	"fmt"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/codegen/sdk"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// bigqueryType maps BigQuery/GoogleSQL types to Go types
// Reference: https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types
func bigqueryType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) string {
	columnType := sdk.DataType(col.Type)
	notNull := col.NotNull || col.IsArray

	// Handle ARRAY types first (before the switch statement)
	// Arrays can be ARRAY<element_type> or just ARRAY
	if len(columnType) >= 6 && columnType[:6] == "ARRAY<" {
		// Parse the element type from ARRAY<element_type>
		elementType, err := ParseBigQueryArrayElementType(columnType)
		if err != nil {
			// If we can't parse the element type, fallback to []interface{}
			return "[]interface{}"
		}

		// Get the Go type for the element type (always treat elements as NOT NULL in arrays)
		elementCol := &plugin.Column{
			Type:    &plugin.Identifier{Name: elementType},
			NotNull: true, // Array elements are never sql.Null*
			IsArray: false,
		}
		goElementType := bigqueryType(req, options, elementCol)

		// Return the slice type
		return "[]" + goElementType
	}

	switch columnType {
	// Integer type - INT64 is the only integer type in BigQuery
	case "INT64", "INTEGER", "INT", "SMALLINT", "BIGINT", "TINYINT", "BYTEINT":
		if notNull {
			return "int64"
		}
		return "sql.NullInt64"

	// Floating point type
	case "FLOAT64", "FLOAT":
		if notNull {
			return "float64"
		}
		return "sql.NullFloat64"

	// Numeric types - BigQuery NUMERIC and BIGNUMERIC
	case "NUMERIC", "DECIMAL":
		// NUMERIC has precision 38, scale 9
		// Use *big.Rat for exact decimal representation
		return "*big.Rat"

	case "BIGNUMERIC", "BIGDECIMAL":
		// BIGNUMERIC has precision 76.76, scale 38
		// Use *big.Rat for exact decimal representation
		return "*big.Rat"

	// Boolean
	case "BOOL", "BOOLEAN":
		if notNull {
			return "bool"
		}
		return "sql.NullBool"

	// String type
	case "STRING":
		if notNull {
			return "string"
		}
		return "sql.NullString"

	// Bytes type
	case "BYTES":
		if col.IsArray {
			return "[][]byte"
		}
		// BYTES can be null
		if notNull {
			return "[]byte"
		}
		// sql.NullString can be used as a workaround, but []byte with pointer is better
		return "[]byte"

	// Date and time types
	// BigQuery has distinct temporal types:
	// - DATE, TIME, DATETIME are timezone-agnostic → use civil types
	// - TIMESTAMP has timezone (always UTC) → use time.Time
	// Reference: https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types#datetime_types
	case "DATE":
		// DATE represents a calendar date independent of timezone
		// Canonical mapping: DATE → civil.Date
		if notNull {
			return "civil.Date"
		}
		// TODO: Use sql.Null[civil.Date] when available in future Go versions
		// For now, use civil.Date with pointer for nullability
		return "*civil.Date"

	case "DATETIME":
		// DATETIME represents a date and time without timezone
		// Canonical mapping: DATETIME → civil.DateTime
		if notNull {
			return "civil.DateTime"
		}
		// TODO: Use sql.Null[civil.DateTime] when available in future Go versions
		return "*civil.DateTime"

	case "TIME":
		// TIME represents time-of-day independent of date and timezone
		// Canonical mapping: TIME → civil.Time
		if notNull {
			return "civil.Time"
		}
		// TODO: Use sql.Null[civil.Time] when available in future Go versions
		return "*civil.Time"

	case "TIMESTAMP":
		// TIMESTAMP represents an absolute point in time with microsecond precision
		// Always in UTC timezone → time.Time is correct
		if notNull {
			return "time.Time"
		}
		return "sql.NullTime"

	case "INTERVAL":
		// INTERVAL represents a duration
		// Map to string for now
		if notNull {
			return "string"
		}
		return "sql.NullString"

	// Geography type (GIS data)
	case "GEOGRAPHY":
		// Geography is typically returned as WKT string
		if notNull {
			return "string"
		}
		return "sql.NullString"

	// JSON type
	case "JSON":
		// JSON is best mapped to json.RawMessage for efficient handling
		// json.RawMessage is []byte, which can be nil for NULL values
		return "json.RawMessage"

	// ARRAY types without element type specification (fallback)
	case "ARRAY":
		// Plain ARRAY without element type - fallback to []interface{}
		return "[]interface{}"

	// STRUCT types
	case "STRUCT":
		// Structs are complex types with named fields
		// For now, return a map or interface{}
		// TODO: Generate proper Go struct types for STRUCT definitions
		return "map[string]interface{}"

	default:
		// For unknown types, return interface{}
		return "interface{}"
	}
}

// bigqueryTypeGo is a helper that wraps bigqueryType and handles package imports
func bigqueryTypeGo(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) string {
	typ := bigqueryType(req, options, col)

	// Add necessary imports based on type
	switch typ {
	case "time.Time", "sql.NullTime":
		// These require time and database/sql imports
		// The imports are typically handled elsewhere in codegen
	case "sql.NullInt64", "sql.NullFloat64", "sql.NullBool", "sql.NullString":
		// These require database/sql import
	}

	return typ
}

// IsBigQueryArray checks if a BigQuery column is an ARRAY type
func IsBigQueryArray(col *plugin.Column) bool {
	return col.IsArray || sdk.DataType(col.Type) == "ARRAY"
}

// IsBigQueryStruct checks if a BigQuery column is a STRUCT type
func IsBigQueryStruct(col *plugin.Column) bool {
	return sdk.DataType(col.Type) == "STRUCT"
}

// ParseBigQueryArrayElementType extracts the element type from ARRAY<T>
// Returns the element type name, or an error if parsing fails
// Handles nested types like ARRAY<STRUCT<...>> and ARRAY<ARRAY<...>>
func ParseBigQueryArrayElementType(typeName string) (string, error) {
	if len(typeName) < 7 || typeName[:6] != "ARRAY<" {
		return "", fmt.Errorf("invalid ARRAY type: %s", typeName)
	}

	// Find the matching closing bracket by counting < and >
	depth := 0
	start := 6 // After "ARRAY<"

	for i := start; i < len(typeName); i++ {
		switch typeName[i] {
		case '<':
			depth++
		case '>':
			if depth == 0 {
				// Found the matching closing bracket
				return typeName[start:i], nil
			}
			depth--
		}
	}

	return "", fmt.Errorf("invalid ARRAY type (mismatched brackets): %s", typeName)
}
