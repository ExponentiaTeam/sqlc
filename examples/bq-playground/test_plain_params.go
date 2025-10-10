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

// Test if viant/bigquery accepts plain Go values as parameters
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

	fmt.Println("Testing PLAIN Go values as parameters with viant/bigquery")
	fmt.Println("==========================================================")

	// Test 1: plain string
	fmt.Println("\n1. Plain string: \"Electronics\"")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.products WHERE category = ?",
		"Electronics")

	// Test 2: plain int64
	fmt.Println("\n2. Plain int64: 1")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.users WHERE id = ?",
		int64(1))

	// Test 3: plain bool
	fmt.Println("\n3. Plain bool: true")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.users WHERE is_active = ?",
		true)

	// Test 4: plain bool: false
	fmt.Println("\n4. Plain bool: false")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.users WHERE is_active = ?",
		false)

	fmt.Println("\n==========================================================")
	fmt.Println("Summary:")
	fmt.Println("If all pass → Driver needs PLAIN values, not sql.Null*")
	fmt.Println("This means sqlc must unwrap sql.Null* when passing parameters")
}

func testQuery(db *sql.DB, ctx context.Context, query string, param interface{}) {
	rows, err := db.QueryContext(ctx, query, param)
	if err != nil {
		fmt.Printf("   ❌ FAILED: %v\n", err)
		return
	}
	defer rows.Close()

	if rows.Next() {
		var result interface{}
		if err := rows.Scan(&result); err != nil {
			fmt.Printf("   ❌ SCAN ERROR: %v\n", err)
			return
		}
		fmt.Printf("   ✅ SUCCESS: result = %v\n", result)
	} else {
		fmt.Printf("   ⚠️  No rows returned\n")
	}
}
