//go:build bigquery

package golang

import (
	"testing"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// Test that sql.Null* parameter unwrapping only happens for BigQuery
func TestQueryValue_Params_BigQueryUnwrapping(t *testing.T) {
	tests := []struct {
		name           string
		engine         string
		typ            string
		paramName      string
		sqlDriver      opts.SQLDriver
		expectedOutput string
	}{
		{
			name:           "BigQuery unwraps sql.NullInt64",
			engine:         "bigquery",
			typ:            "sql.NullInt64",
			paramName:      "userID",
			sqlDriver:      opts.SQLDriverLibPQ, // BigQuery uses stdlib, defaults to LibPQ
			expectedOutput: "userID.Int64",
		},
		{
			name:           "BigQuery unwraps sql.NullBool",
			engine:         "bigquery",
			typ:            "sql.NullBool",
			paramName:      "isActive",
			sqlDriver:      opts.SQLDriverLibPQ,
			expectedOutput: "isActive.Bool",
		},
		{
			name:           "BigQuery unwraps sql.NullString",
			engine:         "bigquery",
			typ:            "sql.NullString",
			paramName:      "email",
			sqlDriver:      opts.SQLDriverLibPQ,
			expectedOutput: "email.String",
		},
		{
			name:           "BigQuery unwraps sql.NullFloat64",
			engine:         "bigquery",
			typ:            "sql.NullFloat64",
			paramName:      "price",
			sqlDriver:      opts.SQLDriverLibPQ,
			expectedOutput: "price.Float64",
		},
		{
			name:           "BigQuery unwraps sql.NullTime",
			engine:         "bigquery",
			typ:            "sql.NullTime",
			paramName:      "createdAt",
			sqlDriver:      opts.SQLDriverLibPQ,
			expectedOutput: "createdAt.Time",
		},
		{
			name:           "PostgreSQL does NOT unwrap sql.NullInt64",
			engine:         "postgresql",
			typ:            "sql.NullInt64",
			paramName:      "userID",
			sqlDriver:      opts.SQLDriverLibPQ,
			expectedOutput: "userID", // NOT unwrapped
		},
		{
			name:           "MySQL does NOT unwrap sql.NullInt64",
			engine:         "mysql",
			typ:            "sql.NullInt64",
			paramName:      "userID",
			sqlDriver:      opts.SQLDriverGoSQLDriverMySQL,
			expectedOutput: "userID", // NOT unwrapped
		},
		{
			name:           "PGX does NOT unwrap sql.NullInt64",
			engine:         "postgresql",
			typ:            "sql.NullInt64",
			paramName:      "userID",
			sqlDriver:      opts.SQLDriverPGXV5,
			expectedOutput: "userID", // NOT unwrapped
		},
		{
			name:           "BigQuery plain int64 not affected",
			engine:         "bigquery",
			typ:            "int64",
			paramName:      "id",
			sqlDriver:      opts.SQLDriverLibPQ,
			expectedOutput: "id", // Plain types pass through
		},
		{
			name:           "BigQuery plain string not affected",
			engine:         "bigquery",
			typ:            "string",
			paramName:      "name",
			sqlDriver:      opts.SQLDriverLibPQ,
			expectedOutput: "name", // Plain types pass through
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qv := QueryValue{
				Name:      tt.paramName,
				Typ:       tt.typ,
				Engine:    tt.engine,
				SQLDriver: tt.sqlDriver,
				Column:    &plugin.Column{}, // Provide empty column to avoid nil pointer
			}

			result := qv.Params()

			if result != tt.expectedOutput {
				t.Errorf("Expected %q, got %q", tt.expectedOutput, result)
			}
		})
	}
}

// Test that multiple parameters are unwrapped correctly
func TestQueryValue_Params_MultipleParameters(t *testing.T) {
	qv := QueryValue{
		Name:   "arg",
		Emit:   true, // This makes it emit "arg.Field" syntax instead of just "field"
		Engine: "bigquery",
		Struct: &Struct{
			Fields: []Field{
				{Name: "Email", Type: "sql.NullString", Column: &plugin.Column{}},
				{Name: "Age", Type: "sql.NullInt64", Column: &plugin.Column{}},
				{Name: "IsActive", Type: "sql.NullBool", Column: &plugin.Column{}},
				{Name: "CreatedAt", Type: "time.Time", Column: &plugin.Column{}}, // Non-null type
			},
		},
		SQLDriver: opts.SQLDriverLibPQ,
	}

	result := qv.Params()

	// With 4 parameters (>3), the code formats with newlines
	expected := "\narg.Email.String,\narg.Age.Int64,\narg.IsActive.Bool,\narg.CreatedAt,\n"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

// Test edge case: Unknown sql.Null* type passes through unchanged
func TestQueryValue_Params_UnknownNullType(t *testing.T) {
	qv := QueryValue{
		Name:      "customParam",
		Typ:       "sql.NullCustomType",
		Engine:    "bigquery",
		SQLDriver: opts.SQLDriverLibPQ,
		Column:    &plugin.Column{},
	}

	result := qv.Params()

	// Unknown types should pass through unchanged
	expected := "customParam"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

// Test that empty engine string doesn't cause unwrapping
func TestQueryValue_Params_EmptyEngine(t *testing.T) {
	qv := QueryValue{
		Name:      "userID",
		Typ:       "sql.NullInt64",
		Engine:    "", // Empty engine
		SQLDriver: opts.SQLDriverLibPQ,
		Column:    &plugin.Column{},
	}

	result := qv.Params()

	// Should not unwrap with empty engine
	expected := "userID"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}
