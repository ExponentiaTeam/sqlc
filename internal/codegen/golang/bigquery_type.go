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
		// Map to string for safety, or use a decimal library
		if notNull {
			return "string"
		}
		return "sql.NullString"

	case "BIGNUMERIC", "BIGDECIMAL":
		// BIGNUMERIC has precision 76.76, scale 38
		// Map to string for safety, or use a decimal library
		if notNull {
			return "string"
		}
		return "sql.NullString"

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
	case "DATE":
		if notNull {
			return "time.Time"
		}
		return "sql.NullTime"

	case "DATETIME":
		if notNull {
			return "time.Time"
		}
		return "sql.NullTime"

	case "TIME":
		// TIME in BigQuery is time of day independent of date
		// Can be represented as time.Time with a reference date, or as string
		if notNull {
			return "string"
		}
		return "sql.NullString"

	case "TIMESTAMP":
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
		// JSON can be mapped to string, or json.RawMessage
		if notNull {
			return "string"
		}
		return "sql.NullString"

	// ARRAY types
	case "ARRAY":
		// Arrays in BigQuery are complex - they need the element type
		// For now, return a generic interface{} or []interface{}
		// TODO: Parse ARRAY<element_type> and generate appropriate Go slice type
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
func ParseBigQueryArrayElementType(typeName string) (string, error) {
	// TODO: Implement proper parser for ARRAY<element_type>
	// For now, return a simple implementation
	if len(typeName) < 7 || typeName[:6] != "ARRAY<" || typeName[len(typeName)-1] != '>' {
		return "", fmt.Errorf("invalid ARRAY type: %s", typeName)
	}
	return typeName[6 : len(typeName)-1], nil
}
