// +build manual

package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/viant/bigquery"
)

// Manual test to understand how viant/bigquery driver handles parameters
// Run with: go run test_driver.go
func main() {
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		log.Fatal("GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	projectID := "gifted-airway-459807-s9"
	datasetID := "sqlce2etest"
	dsn := fmt.Sprintf("bigquery://%s/%s", projectID, datasetID)

	db, err := sql.Open("bigquery", dsn)
	if err != nil {
		log.Fatalf("Failed to open connection: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// Test 1: Query with no parameters
	fmt.Println("Test 1: Query with no parameters")
	rows, err := db.QueryContext(ctx, "SELECT COUNT(*) as count FROM sqlce2etest.users WHERE is_active = TRUE")
	if err != nil {
		log.Printf("  FAILED: %v", err)
	} else {
		var count int64
		if rows.Next() {
			rows.Scan(&count)
			fmt.Printf("  SUCCESS: Found %d active users\n", count)
		}
		rows.Close()
	}

	// Test 2: Query with plain int64 parameter
	fmt.Println("\nTest 2: Query with plain int64 parameter (LIMIT)")
	rows, err = db.QueryContext(ctx, "SELECT id, username FROM sqlce2etest.users LIMIT ?", int64(2))
	if err != nil {
		log.Printf("  FAILED: %v", err)
	} else {
		count := 0
		for rows.Next() {
			var id int64
			var username string
			rows.Scan(&id, &username)
			count++
		}
		fmt.Printf("  SUCCESS: Retrieved %d users\n", count)
		rows.Close()
	}

	// Test 3: Query with sql.NullString (Valid=true)
	fmt.Println("\nTest 3: Query with sql.NullString{Valid: true}")
	category := sql.NullString{String: "Electronics", Valid: true}
	rows, err = db.QueryContext(ctx, "SELECT COUNT(*) FROM sqlce2etest.products WHERE category = ?", category)
	if err != nil {
		log.Printf("  FAILED: %v", err)
	} else {
		var count int64
		if rows.Next() {
			rows.Scan(&count)
			fmt.Printf("  SUCCESS: Found %d products\n", count)
		}
		rows.Close()
	}

	// Test 4: Query with plain string (unwrapped)
	fmt.Println("\nTest 4: Query with plain string (unwrapped)")
	rows, err = db.QueryContext(ctx, "SELECT COUNT(*) FROM sqlce2etest.products WHERE category = ?", "Electronics")
	if err != nil {
		log.Printf("  FAILED: %v", err)
	} else {
		var count int64
		if rows.Next() {
			rows.Scan(&count)
			fmt.Printf("  SUCCESS: Found %d products\n", count)
		}
		rows.Close()
	}

	// Test 5: Query with sql.NullInt64 (Valid=true)
	fmt.Println("\nTest 5: Query with sql.NullInt64{Valid: true}")
	userID := sql.NullInt64{Int64: 1, Valid: true}
	rows, err = db.QueryContext(ctx, "SELECT COUNT(*) FROM sqlce2etest.orders WHERE user_id = ?", userID)
	if err != nil {
		log.Printf("  FAILED: %v", err)
	} else {
		var count int64
		if rows.Next() {
			rows.Scan(&count)
			fmt.Printf("  SUCCESS: Found %d orders\n", count)
		}
		rows.Close()
	}

	// Test 6: Query with plain int64 (unwrapped)
	fmt.Println("\nTest 6: Query with plain int64 (unwrapped)")
	rows, err = db.QueryContext(ctx, "SELECT COUNT(*) FROM sqlce2etest.orders WHERE user_id = ?", int64(1))
	if err != nil {
		log.Printf("  FAILED: %v", err)
	} else {
		var count int64
		if rows.Next() {
			rows.Scan(&count)
			fmt.Printf("  SUCCESS: Found %d orders\n", count)
		}
		rows.Close()
	}

	fmt.Println("\n=== Summary ===")
	fmt.Println("This test helps us understand which parameter types work with viant/bigquery driver")
}
