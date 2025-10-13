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

// TestLORWEBTablesIntegration tests queries against real LORWEB tables
// This test requires:
// - BIGQUERY_PROJECT_ID environment variable (should be gifted-airway-459807-s9)
// - GOOGLE_APPLICATION_CREDENTIALS pointing to test_credentials.json
// - Dataset: stg_LORWEB
// - Tables: 1ADQPayment, lorweb_internal_roles, lorweb_internal_users
func TestLORWEBTablesIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	projectID := os.Getenv("BIGQUERY_PROJECT_ID")
	if projectID == "" {
		projectID = "gifted-airway-459807-s9" // Default from TESTING_BIGQUERY.md
	}

	// Check for credentials
	credsFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if credsFile == "" {
		// Try default location
		credsFile = "test_credentials.json"
		if _, err := os.Stat(credsFile); err != nil {
			t.Skip("test_credentials.json not found and GOOGLE_APPLICATION_CREDENTIALS not set")
		}
	}

	var clientOpts []option.ClientOption
	clientOpts = append(clientOpts, option.WithCredentialsFile(credsFile))

	client, err := bigquery.NewClient(ctx, projectID, clientOpts...)
	if err != nil {
		t.Fatalf("BigQuery client creation failed: %s", err)
	}
	defer client.Close()

	const dataset = "stg_LORWEB"

	t.Run("Query1ADQPayment", func(t *testing.T) {
		// Test basic SELECT query on 1ADQPayment table (200 rows)
		query := client.Query(`
			SELECT id, ADQPSPName, ADQGAmount, ADQGCurrency, ADQOpDate
			FROM ` + "`gifted-airway-459807-s9.stg_LORWEB.1ADQPayment`" + `
			WHERE ADQGAmount IS NOT NULL
			ORDER BY ADQOpDate DESC
			LIMIT 10
		`)

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute 1ADQPayment query: %v", err)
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
			t.Logf("Payment: id=%v, PSP=%v, amount=%v, currency=%v, date=%v",
				row[0], row[1], row[2], row[3], row[4])
		}

		if rowCount == 0 {
			t.Error("expected at least one row from 1ADQPayment table")
		} else {
			t.Logf("✓ Successfully read %d payment records", rowCount)
		}
	})

	t.Run("Query1ADQPaymentAggregations", func(t *testing.T) {
		// Test aggregation queries
		query := client.Query(`
			SELECT
				ADQPSPName,
				COUNT(*) as payment_count,
				SUM(ADQGAmount) as total_amount,
				AVG(ADQGAmount) as avg_amount
			FROM ` + "`gifted-airway-459807-s9.stg_LORWEB.1ADQPayment`" + `
			WHERE ADQGAmount IS NOT NULL
			GROUP BY ADQPSPName
			ORDER BY total_amount DESC
			LIMIT 5
		`)

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute aggregation query: %v", err)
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
			t.Logf("PSP Stats: name=%v, count=%v, total=%v, avg=%v",
				row[0], row[1], row[2], row[3])
		}

		if rowCount > 0 {
			t.Logf("✓ Successfully executed aggregation query with %d result rows", rowCount)
		}
	})

	t.Run("QueryLorwebInternalRoles", func(t *testing.T) {
		// Test query on table with JSON datatype
		query := client.Query(`
			SELECT id, name, created_at, menus
			FROM ` + "`gifted-airway-459807-s9.stg_LORWEB.lorweb_internal_roles`" + `
			LIMIT 10
		`)

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute lorweb_internal_roles query: %v", err)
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
			t.Logf("Role: id=%v, name=%v, created_at=%v, menus=%v",
				row[0], row[1], row[2], row[3])
		}

		if rowCount == 0 {
			t.Log("⚠ No rows found in lorweb_internal_roles (table might be empty)")
		} else {
			t.Logf("✓ Successfully read %d role records (with JSON menus field)", rowCount)
		}
	})

	t.Run("QueryLorwebInternalUsers", func(t *testing.T) {
		// Test query on table with ARRAY datatype
		query := client.Query(`
			SELECT id, user_id, user_email, role, countries
			FROM ` + "`gifted-airway-459807-s9.stg_LORWEB.lorweb_internal_users`" + `
			LIMIT 10
		`)

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute lorweb_internal_users query: %v", err)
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
			t.Logf("User: id=%v, user_id=%v, email=%v, role=%v, countries=%v",
				row[0], row[1], row[2], row[3], row[4])
		}

		if rowCount == 0 {
			t.Log("⚠ No rows found in lorweb_internal_users (table might be empty)")
		} else {
			t.Logf("✓ Successfully read %d user records (with ARRAY countries field)", rowCount)
		}
	})

	t.Run("VerifyTableMetadata", func(t *testing.T) {
		// Verify table metadata from INFORMATION_SCHEMA
		tables := []string{"1ADQPayment", "lorweb_internal_roles", "lorweb_internal_users"}

		for _, tableName := range tables {
			query := client.Query(`
				SELECT
					column_name,
					data_type,
					is_nullable
				FROM INFORMATION_SCHEMA.COLUMNS
				WHERE table_schema = @dataset AND table_name = @table
				ORDER BY ordinal_position
			`)
			query.Parameters = []bigquery.QueryParameter{
				{Name: "dataset", Value: dataset},
				{Name: "table", Value: tableName},
			}

			it, err := query.Read(ctx)
			if err != nil {
				t.Errorf("failed to query metadata for table %s: %v", tableName, err)
				continue
			}

			columnCount := 0
			t.Logf("\nTable: %s.%s", dataset, tableName)
			for {
				var row []bigquery.Value
				err := it.Next(&row)
				if err == iterator.Done {
					break
				}
				if err != nil {
					t.Errorf("failed to read metadata row: %v", err)
					break
				}
				columnCount++
				t.Logf("  Column: %s (%s, nullable=%s)", row[0], row[1], row[2])
			}

			if columnCount == 0 {
				t.Errorf("❌ No columns found for table %s (table might not exist)", tableName)
			} else {
				t.Logf("✓ Found %d columns in table %s", columnCount, tableName)
			}
		}
	})

	t.Run("QueryWithParameterizedFilters", func(t *testing.T) {
		// Test parameterized queries (BigQuery uses @param syntax)
		query := client.Query(`
			SELECT id, ADQPSPName, ADQGAmount, ADQGCurrency
			FROM ` + "`gifted-airway-459807-s9.stg_LORWEB.1ADQPayment`" + `
			WHERE ADQGAmount > @min_amount
			ORDER BY ADQGAmount DESC
			LIMIT @limit_count
		`)
		query.Parameters = []bigquery.QueryParameter{
			{Name: "min_amount", Value: 100.0},
			{Name: "limit_count", Value: 5},
		}

		it, err := query.Read(ctx)
		if err != nil {
			t.Fatalf("failed to execute parameterized query: %v", err)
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
			t.Logf("High value payment: id=%v, PSP=%v, amount=%v, currency=%v",
				row[0], row[1], row[2], row[3])
		}

		if rowCount > 0 {
			t.Logf("✓ Successfully executed parameterized query with %d results", rowCount)
		}
	})
}
