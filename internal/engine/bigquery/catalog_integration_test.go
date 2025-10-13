//go:build bigquery

package bigquery

import (
	"context"
	"os"
	"testing"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// TestCatalogWithRealBigQuery tests catalog integration with a real BigQuery instance
// This test requires:
// - BIGQUERY_PROJECT_ID environment variable
// - GOOGLE_APPLICATION_CREDENTIALS pointing to test_credentials.json
func TestCatalogWithRealBigQuery(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	projectID := os.Getenv("BIGQUERY_PROJECT_ID")
	if projectID == "" {
		t.Skip("BIGQUERY_PROJECT_ID is empty")
	}

	// Check for credentials
	credsFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	var clientOpts []option.ClientOption
	if credsFile != "" {
		clientOpts = append(clientOpts, option.WithCredentialsFile(credsFile))
	}

	client, err := bigquery.NewClient(ctx, projectID, clientOpts...)
	if err != nil {
		t.Fatalf("BigQuery client creation failed: %s", err)
	}
	defer client.Close()

	t.Run("QueryInformationSchemaSchemata", func(t *testing.T) {
		query := client.Query(`
			SELECT catalog_name, schema_name
			FROM INFORMATION_SCHEMA.SCHEMATA
			LIMIT 5
		`)

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute INFORMATION_SCHEMA.SCHEMATA query: %v", err)
		}

		rowCount := 0
		for {
			var row []bigquery.Value
			err := it.Next(&row)
			if err == iterator.Done {
				break
			}
			if err != nil {
				t.Fatalf("failed to read row: %v", err)
			}
			rowCount++
			t.Logf("Schema: catalog=%v, schema=%v", row[0], row[1])
		}

		if rowCount == 0 {
			t.Error("expected at least one schema from INFORMATION_SCHEMA.SCHEMATA")
		}
	})

	t.Run("QueryInformationSchemaTables", func(t *testing.T) {
		// Use a known dataset if available
		datasetID := os.Getenv("BIGQUERY_TEST_DATASET")
		if datasetID == "" {
			t.Skip("BIGQUERY_TEST_DATASET not set, skipping table query test")
		}

		query := client.Query(`
			SELECT table_catalog, table_schema, table_name, table_type
			FROM INFORMATION_SCHEMA.TABLES
			WHERE table_schema = @dataset
			LIMIT 10
		`)
		query.Parameters = []bigquery.QueryParameter{
			{Name: "dataset", Value: datasetID},
		}

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute INFORMATION_SCHEMA.TABLES query: %v", err)
		}

		rowCount := 0
		for {
			var row []bigquery.Value
			err := it.Next(&row)
			if err == iterator.Done {
				break
			}
			if err != nil {
				t.Fatalf("failed to read row: %v", err)
			}
			rowCount++
			t.Logf("Table: catalog=%v, schema=%v, name=%v, type=%v",
				row[0], row[1], row[2], row[3])
		}

		t.Logf("Found %d tables in dataset %s", rowCount, datasetID)
	})

	t.Run("QueryInformationSchemaColumns", func(t *testing.T) {
		datasetID := os.Getenv("BIGQUERY_TEST_DATASET")
		tableName := os.Getenv("BIGQUERY_TEST_TABLE")

		if datasetID == "" || tableName == "" {
			t.Skip("BIGQUERY_TEST_DATASET or BIGQUERY_TEST_TABLE not set")
		}

		query := client.Query(`
			SELECT
				table_catalog,
				table_schema,
				table_name,
				column_name,
				ordinal_position,
				is_nullable,
				data_type
			FROM INFORMATION_SCHEMA.COLUMNS
			WHERE table_schema = @dataset AND table_name = @table
			ORDER BY ordinal_position
		`)
		query.Parameters = []bigquery.QueryParameter{
			{Name: "dataset", Value: datasetID},
			{Name: "table", Value: tableName},
		}

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute INFORMATION_SCHEMA.COLUMNS query: %v", err)
		}

		rowCount := 0
		for {
			var row []bigquery.Value
			err := it.Next(&row)
			if err == iterator.Done {
				break
			}
			if err != nil {
				t.Fatalf("failed to read row: %v", err)
			}
			rowCount++
			t.Logf("Column: catalog=%v, schema=%v, table=%v, column=%v, pos=%v, nullable=%v, type=%v",
				row[0], row[1], row[2], row[3], row[4], row[5], row[6])
		}

		if rowCount == 0 {
			t.Errorf("expected at least one column from table %s.%s", datasetID, tableName)
		} else {
			t.Logf("Successfully discovered %d columns from table metadata", rowCount)
		}
	})

	t.Run("VerifyCatalogStructure", func(t *testing.T) {
		// Test that our catalog structure matches BigQuery's actual structure
		catalog := NewCatalog()

		if catalog == nil {
			t.Fatal("NewCatalog returned nil")
		}

		// Verify INFORMATION_SCHEMA exists
		var infoSchema *struct{ Name string }
		for _, schema := range catalog.Schemas {
			if schema.Name == "INFORMATION_SCHEMA" {
				infoSchema = &struct{ Name string }{Name: schema.Name}
				break
			}
		}

		if infoSchema == nil {
			t.Fatal("INFORMATION_SCHEMA not found in catalog")
		}

		// Verify our catalog has the required views
		requiredViews := []string{
			"SCHEMATA",
			"TABLES",
			"COLUMNS",
			"TABLE_OPTIONS",
			"ROUTINES",
		}

		schema := genInformationSchema()
		for _, viewName := range requiredViews {
			found := false
			for _, table := range schema.Tables {
				if table.Rel != nil && table.Rel.Name == viewName {
					found = true
					t.Logf("✓ View %s found in catalog with %d columns",
						viewName, len(table.Columns))
					break
				}
			}
			if !found {
				t.Errorf("Required view %s not found in catalog", viewName)
			}
		}
	})
}

// TestCatalogMetadataAccuracy tests that our catalog metadata matches BigQuery's structure
func TestCatalogMetadataAccuracy(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	projectID := os.Getenv("BIGQUERY_PROJECT_ID")
	if projectID == "" {
		t.Skip("BIGQUERY_PROJECT_ID is empty")
	}

	credsFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	var clientOpts []option.ClientOption
	if credsFile != "" {
		clientOpts = append(clientOpts, option.WithCredentialsFile(credsFile))
	}

	client, err := bigquery.NewClient(ctx, projectID, clientOpts...)
	if err != nil {
		t.Fatalf("BigQuery client creation failed: %s", err)
	}
	defer client.Close()

	// Query actual INFORMATION_SCHEMA.COLUMNS structure
	query := client.Query(`
		SELECT column_name, data_type
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE table_schema = 'INFORMATION_SCHEMA' AND table_name = 'COLUMNS'
		ORDER BY ordinal_position
	`)

	it, err := query.Read(ctx)
	if err != nil {
		t.Fatalf("failed to query INFORMATION_SCHEMA metadata: %v", err)
	}

	actualColumns := make(map[string]string)
	for {
		var row []bigquery.Value
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			t.Fatalf("failed to read row: %v", err)
		}
		colName := row[0].(string)
		dataType := row[1].(string)
		actualColumns[colName] = dataType
		t.Logf("Actual BigQuery column: %s (%s)", colName, dataType)
	}

	// Compare with our catalog definition
	_ = NewCatalog() // Verify catalog creation works
	schema := genInformationSchema()

	var columnsTable *struct {
		Name    string
		Columns []struct{ Name, Type string }
	}

	for _, table := range schema.Tables {
		if table.Rel != nil && table.Rel.Name == "COLUMNS" {
			cols := make([]struct{ Name, Type string }, len(table.Columns))
			for i, col := range table.Columns {
				cols[i].Name = col.Name
				cols[i].Type = col.Type.Name
			}
			columnsTable = &struct {
				Name    string
				Columns []struct{ Name, Type string }
			}{Name: "COLUMNS", Columns: cols}
			break
		}
	}

	if columnsTable == nil {
		t.Fatal("COLUMNS table not found in catalog")
	}

	// Check that all our defined columns exist in actual BigQuery
	for _, col := range columnsTable.Columns {
		if _, exists := actualColumns[col.Name]; !exists {
			t.Errorf("Catalog defines column %s but it doesn't exist in actual BigQuery INFORMATION_SCHEMA.COLUMNS", col.Name)
		} else {
			t.Logf("✓ Column %s exists in both catalog and BigQuery", col.Name)
		}
	}

	t.Logf("Catalog has %d columns defined, BigQuery has %d actual columns",
		len(columnsTable.Columns), len(actualColumns))
}
