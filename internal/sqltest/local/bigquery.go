//go:build bigquery

package local

import (
	"context"
	"fmt"
	"hash/fnv"
	"os"
	"strings"
	"testing"

	"cloud.google.com/go/bigquery"
	"golang.org/x/sync/singleflight"
	"google.golang.org/api/option"

	migrate "github.com/sqlc-dev/sqlc/internal/migrations"
	"github.com/sqlc-dev/sqlc/internal/sql/sqlpath"
)

var bqFlight singleflight.Group

// BigQuery creates a test BigQuery dataset and returns a connection string
// It uses the BIGQUERY_PROJECT_ID environment variable or skips the test
func BigQuery(t *testing.T, migrations []string) string {
	return bigQuery(t, migrations, true)
}

// ReadOnlyBigQuery creates a read-only BigQuery dataset for testing
func ReadOnlyBigQuery(t *testing.T, migrations []string) string {
	return bigQuery(t, migrations, false)
}

func bigQuery(t *testing.T, migrations []string, rw bool) string {
	ctx := context.Background()
	t.Helper()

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

	var seed []string
	files, err := sqlpath.Glob(migrations)
	if err != nil {
		t.Fatal(err)
	}

	h := fnv.New64()
	for _, f := range files {
		blob, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		h.Write(blob)
		seed = append(seed, migrate.RemoveRollbackStatements(string(blob)))
	}

	var datasetName string
	if rw {
		datasetName = fmt.Sprintf("sqlc_test_%s", id())
	} else {
		datasetName = fmt.Sprintf("sqlc_test_%x", h.Sum(nil))
	}

	// BigQuery dataset names must contain only alphanumeric characters and underscores
	datasetName = strings.ReplaceAll(datasetName, "-", "_")

	key := fmt.Sprintf("bigquery://%s/%s", projectID, datasetName)

	_, err, _ = bqFlight.Do(key, func() (interface{}, error) {
		// Check if dataset exists
		dataset := client.Dataset(datasetName)
		_, err := dataset.Metadata(ctx)
		if err == nil {
			t.Logf("dataset exists: %s", datasetName)
			return nil, nil
		}

		t.Logf("creating dataset: %s", datasetName)
		if err := dataset.Create(ctx, &bigquery.DatasetMetadata{
			Location: "US", // Default to US region, can be made configurable
		}); err != nil {
			return nil, fmt.Errorf("failed to create dataset: %w", err)
		}

		// Run migration scripts
		for _, script := range seed {
			if len(strings.TrimSpace(script)) == 0 {
				continue
			}

			// Execute each statement
			query := client.Query(script)
			query.DefaultDatasetID = datasetName
			job, err := query.Run(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to run query: %w", err)
			}

			// Wait for the query to complete
			status, err := job.Wait(ctx)
			if err != nil {
				return nil, fmt.Errorf("query job failed: %w", err)
			}
			if status.Err() != nil {
				return nil, fmt.Errorf("query execution error: %w", status.Err())
			}
		}

		return nil, nil
	})

	// Cleanup function
	if rw || err != nil {
		t.Cleanup(func() {
			dataset := client.Dataset(datasetName)
			// Delete all tables first
			tables := dataset.Tables(ctx)
			for {
				table, err := tables.Next()
				if err != nil {
					break
				}
				if err := table.Delete(ctx); err != nil {
					t.Logf("failed to delete table: %s", err)
				}
			}

			// Delete the dataset
			if err := dataset.DeleteWithContents(ctx); err != nil {
				t.Logf("failed to delete dataset: %s", err)
			}
		})
	}

	if err != nil {
		t.Fatalf("create dataset: %s", err)
	}

	return key
}
