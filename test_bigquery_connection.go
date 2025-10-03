// +build ignore

package main

import (
	"context"
	"fmt"
	"os"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

func main() {
	ctx := context.Background()

	projectID := "gifted-airway-459807-s9"
	credsFile := "test_credentials.json"

	client, err := bigquery.NewClient(ctx, projectID, option.WithCredentialsFile(credsFile))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create BigQuery client: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	fmt.Println("✓ BigQuery client created successfully")

	// Test 1: Query 1ADQPayment table
	fmt.Println("\nTest 1: Querying 1ADQPayment table...")
	query1 := client.Query(`
		SELECT id, ADQPSPName, ADQGAmount, ADQGCurrency
		FROM ` + "`gifted-airway-459807-s9.stg_LORWEB.1ADQPayment`" + `
		LIMIT 3
	`)

	it1, err := query1.Read(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}

	rowCount := 0
	for {
		var row []bigquery.Value
		err := it1.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read row: %v\n", err)
			os.Exit(1)
		}
		rowCount++
		fmt.Printf("  Row %d: id=%v, PSP=%v, amount=%v, currency=%v\n", rowCount, row[0], row[1], row[2], row[3])
	}
	fmt.Printf("✓ Successfully read %d rows from 1ADQPayment\n", rowCount)

	// Test 2: Query lorweb_internal_roles
	fmt.Println("\nTest 2: Querying lorweb_internal_roles table...")
	query2 := client.Query(`
		SELECT id, name, menus
		FROM ` + "`gifted-airway-459807-s9.stg_LORWEB.lorweb_internal_roles`" + `
		LIMIT 2
	`)

	it2, err := query2.Read(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}

	rowCount = 0
	for {
		var row []bigquery.Value
		err := it2.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read row: %v\n", err)
			os.Exit(1)
		}
		rowCount++
		menusStr := "NULL"
		if row[2] != nil {
			menusJSON := row[2].(string)
			if len(menusJSON) > 50 {
				menusStr = menusJSON[:50] + "..."
			} else {
				menusStr = menusJSON
			}
		}
		fmt.Printf("  Row %d: id=%v, name=%v, menus=%v\n", rowCount, row[0], row[1], menusStr)
	}
	fmt.Printf("✓ Successfully read %d rows from lorweb_internal_roles (with JSON menus)\n", rowCount)

	fmt.Println("\n✓ All tests passed! BigQuery connection and queries work correctly.")
}
