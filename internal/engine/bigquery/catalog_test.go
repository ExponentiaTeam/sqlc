//go:build bigquery

package bigquery

import (
	"testing"
)

func TestNewCatalog(t *testing.T) {
	c := NewCatalog()

	if c == nil {
		t.Fatal("NewCatalog() returned nil")
	}

	if c.DefaultSchema != "" {
		t.Errorf("expected empty default schema, got %q", c.DefaultSchema)
	}

	if len(c.Schemas) == 0 {
		t.Fatal("expected at least one schema (INFORMATION_SCHEMA)")
	}

	// Check for INFORMATION_SCHEMA
	found := false
	for _, schema := range c.Schemas {
		if schema.Name == "INFORMATION_SCHEMA" {
			found = true
			break
		}
	}

	if !found {
		t.Error("INFORMATION_SCHEMA not found in catalog schemas")
	}

	// Check search path
	if len(c.SearchPath) != 1 || c.SearchPath[0] != "INFORMATION_SCHEMA" {
		t.Errorf("expected search path [INFORMATION_SCHEMA], got %v", c.SearchPath)
	}
}

func TestInformationSchema(t *testing.T) {
	schema := genInformationSchema()

	if schema == nil {
		t.Fatal("genInformationSchema() returned nil")
	}

	if schema.Name != "INFORMATION_SCHEMA" {
		t.Errorf("expected schema name INFORMATION_SCHEMA, got %q", schema.Name)
	}

	// Check for required tables
	requiredTables := map[string]bool{
		"SCHEMATA": false,
		"TABLES":   false,
		"COLUMNS":  false,
	}

	for _, table := range schema.Tables {
		if table.Rel != nil {
			if _, ok := requiredTables[table.Rel.Name]; ok {
				requiredTables[table.Rel.Name] = true
			}
		}
	}

	for tableName, found := range requiredTables {
		if !found {
			t.Errorf("required table %s not found in INFORMATION_SCHEMA", tableName)
		}
	}

	// Check COLUMNS table structure
	for _, table := range schema.Tables {
		if table.Rel != nil && table.Rel.Name == "COLUMNS" {
			if len(table.Columns) == 0 {
				t.Error("COLUMNS table has no columns defined")
			}

			// Check for required columns
			requiredCols := map[string]bool{
				"table_catalog":    false,
				"table_schema":     false,
				"table_name":       false,
				"column_name":      false,
				"ordinal_position": false,
				"data_type":        false,
			}

			for _, col := range table.Columns {
				if _, ok := requiredCols[col.Name]; ok {
					requiredCols[col.Name] = true
				}
			}

			for colName, found := range requiredCols {
				if !found {
					t.Errorf("required column %s not found in COLUMNS table", colName)
				}
			}
			break
		}
	}
}

func TestToPointer(t *testing.T) {
	x := 42
	ptr := toPointer(x)

	if ptr == nil {
		t.Fatal("toPointer returned nil")
	}

	if *ptr != x {
		t.Errorf("expected *ptr = %d, got %d", x, *ptr)
	}

	// Test that different calls return different pointers
	ptr1 := toPointer(10)
	ptr2 := toPointer(10)

	if ptr1 == ptr2 {
		t.Error("toPointer should return different pointers for different calls")
	}
}
