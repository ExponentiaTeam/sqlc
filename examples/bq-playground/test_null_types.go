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

// Test if viant/bigquery properly handles sql.Null* types
// This is CRITICAL for sqlc's partial update pattern to work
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

	fmt.Println("Testing sql.Null* types with viant/bigquery driver")
	fmt.Println("============================================")

	// Test 1: sql.NullString with Valid=true
	fmt.Println("\n1. sql.NullString{String: \"Electronics\", Valid: true}")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.products WHERE category = ?",
		sql.NullString{String: "Electronics", Valid: true})

	// Test 2: sql.NullString with Valid=false (should treat as NULL)
	fmt.Println("\n2. sql.NullString{Valid: false} (NULL)")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.products WHERE category IS NULL OR category = ?",
		sql.NullString{Valid: false})

	// Test 3: sql.NullInt64 with Valid=true
	fmt.Println("\n3. sql.NullInt64{Int64: 1, Valid: true}")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.orders WHERE user_id = ?",
		sql.NullInt64{Int64: 1, Valid: true})

	// Test 4: sql.NullInt64 with Valid=false
	fmt.Println("\n4. sql.NullInt64{Valid: false} (NULL)")
	testQuery(db, ctx,
		"SELECT COUNT(*) FROM sqlce2etest.orders WHERE user_id IS NULL OR user_id = ?",
		sql.NullInt64{Valid: false})

	// Test 5: COALESCE pattern (critical for partial updates)
	fmt.Println("\n5. COALESCE pattern with sql.NullString (partial update simulation)")
	testQuery(db, ctx,
		"SELECT COALESCE(?, 'default_value') as result FROM (SELECT 1) t",
		sql.NullString{String: "new_value", Valid: true})

	fmt.Println("\n6. COALESCE pattern with sql.NullString{Valid: false}")
	testQuery(db, ctx,
		"SELECT COALESCE(?, 'default_value') as result FROM (SELECT 1) t",
		sql.NullString{Valid: false})

	fmt.Println("\n============================================")
	fmt.Println("Summary:")
	fmt.Println("If tests 1, 3, 5 pass → Driver works with sql.Null* (Good!)")
	fmt.Println("If any fail → Driver doesn't support sql.Null* (Need different driver)")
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
