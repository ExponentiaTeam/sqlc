package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/viant/bigquery"
)

func main() {
	projectID := "gifted-airway-459807-s9"
	datasetID := "sqlce2etest"
	
	// Set credentials
	os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "/Users/alfonso/exponentia/sqlc/test_credentials.json")
	
	dsn := fmt.Sprintf("bigquery://%s/%s", projectID, datasetID)
	db, err := sql.Open("bigquery", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	ctx := context.Background()
	
	// Test 1: Plain bool value (works)
	fmt.Println("Test 1: Plain bool value")
	rows, err := db.QueryContext(ctx, "SELECT * FROM sqlce2etest.users WHERE is_active = ?", true)
	if err != nil {
		fmt.Printf("  ERROR: %v\n", err)
	} else {
		rows.Close()
		fmt.Println("  SUCCESS")
	}
	
	// Test 2: sql.NullBool (should work if driver respects driver.Valuer)
	fmt.Println("\nTest 2: sql.NullBool")
	nb := sql.NullBool{Bool: true, Valid: true}
	rows, err = db.QueryContext(ctx, "SELECT * FROM sqlce2etest.users WHERE is_active = ?", nb)
	if err != nil {
		fmt.Printf("  ERROR: %v\n", err)
		fmt.Println("  This proves the viant/bigquery driver doesn't respect driver.Valuer!")
	} else {
		rows.Close()
		fmt.Println("  SUCCESS")
	}
}
