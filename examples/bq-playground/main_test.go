package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	_ "github.com/viant/bigquery"
	"github.com/sqlc-dev/sqlc/examples/bq-playground/db"
)

const (
	projectID = "gifted-airway-459807-s9"
	datasetID = "sqlce2etest"
)

func getConnectionString() string {
	return fmt.Sprintf("bigquery://%s/%s?", projectID, datasetID)
}

func TestProductsWithArraysAndJSON(t *testing.T) {
	// Check if credentials are available
	credsPath := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if credsPath == "" {
		t.Skip("Skipping BigQuery test: GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	connStr := getConnectionString()
	database, err := sql.Open("bigquery", connStr)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	ctx := context.Background()
	queries := db.New(database)

	// Test 1: Get product with arrays and JSON
	t.Run("GetProductWithArraysAndJSON", func(t *testing.T) {
		row, err := queries.GetProductWithArraysAndJSON(ctx, 1)
		if err != nil {
			t.Fatalf("Failed to query product: %v", err)
		}

		t.Logf("Product ID: %d", row.ID)
		t.Logf("Product Name: %s", row.Name)
		t.Logf("Product Price: %s", row.Price)
		t.Logf("Product Tags (raw): %#v (type: %T)", row.Tags, row.Tags)
		t.Logf("Product Related IDs (raw): %#v (type: %T)", row.RelatedProductIds, row.RelatedProductIds)
		t.Logf("Product Specifications (JSON): %s", string(row.Specifications))

		// Verify tags array
		if row.Tags != nil {
			// Even though it's interface{}, the driver should return []interface{} with string elements
			tags, ok := row.Tags.([]interface{})
			if !ok {
				t.Errorf("Expected Tags to be []interface{}, got %T", row.Tags)
			} else {
				t.Logf("Tags count: %d", len(tags))
				for i, tag := range tags {
					t.Logf("  Tag[%d]: %v (type: %T)", i, tag, tag)
				}
			}
		}

		// Verify related product IDs array
		if row.RelatedProductIds != nil {
			relatedIDs, ok := row.RelatedProductIds.([]interface{})
			if !ok {
				t.Errorf("Expected RelatedProductIds to be []interface{}, got %T", row.RelatedProductIds)
			} else {
				t.Logf("Related IDs count: %d", len(relatedIDs))
				for i, id := range relatedIDs {
					t.Logf("  RelatedID[%d]: %v (type: %T)", i, id, id)
				}
			}
		}

		// Verify JSON specifications
		if len(row.Specifications) > 0 {
			var specs map[string]interface{}
			if err := json.Unmarshal(row.Specifications, &specs); err != nil {
				t.Errorf("Failed to unmarshal specifications: %v", err)
			} else {
				t.Logf("Specifications parsed successfully:")
				for k, v := range specs {
					t.Logf("  %s: %v", k, v)
				}
			}
		}
	})

	// Test 2: List products with tags
	t.Run("ListProductsWithMultipleTags", func(t *testing.T) {
		rows, err := queries.ListProductsByMultipleTags(ctx)
		if err != nil {
			t.Fatalf("Failed to query products: %v", err)
		}

		t.Logf("Found %d products with tags", len(rows))
		for _, row := range rows {
			t.Logf("  Product: %s (ID: %d, Price: %s)", row.Name, row.ID, row.Price)
			if row.Tags != nil {
				tags, ok := row.Tags.([]interface{})
				if ok {
					t.Logf("    Tags: %v", tags)
				}
			}
		}

		if len(rows) == 0 {
			t.Error("Expected at least one product with tags")
		}
	})

	// Test 3: Get JSON specifications
	t.Run("GetProductJSON", func(t *testing.T) {
		row, err := queries.GetProductJSON(ctx, 2)
		if err != nil {
			t.Fatalf("Failed to query product JSON: %v", err)
		}

		t.Logf("Product: %s (ID: %d)", row.Name, row.ID)
		t.Logf("Specifications (raw JSON): %s", string(row.Specifications))

		var specs map[string]interface{}
		if err := json.Unmarshal(row.Specifications, &specs); err != nil {
			t.Fatalf("Failed to unmarshal JSON: %v", err)
		}

		// Verify specific fields
		if dpi, ok := specs["dpi"]; ok {
			t.Logf("DPI: %v", dpi)
		}
		if wireless, ok := specs["wireless"]; ok {
			t.Logf("Wireless: %v", wireless)
		}
	})
}
