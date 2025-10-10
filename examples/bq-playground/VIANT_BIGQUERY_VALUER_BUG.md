
  ---
  Bug: driver.Valuer interface not respected for query parameters

  Summary

  The viant/bigquery driver does not respect Go's driver.Valuer interface when passing parameters to queries. This causes
  queries with sql.Null* types (like sql.NullBool, sql.NullInt64, etc.) to fail, even though these types implement
  driver.Valuer.

  Expected Behavior

  According to Go's database/sql contract, when a value implements the driver.Valuer interface, the driver should call the
  Value() method to extract the underlying value before sending it to the database. All standard sql.Null* types implement this
   interface:

  type NullInt64 struct {
      Int64 int64
      Valid bool
  }

  func (n NullInt64) Value() (driver.Value, error) {
      if !n.Valid {
          return nil, nil
      }
      return n.Int64, nil
  }

  Other drivers (PostgreSQL's lib/pq, pgx, MySQL's go-sql-driver/mysql) correctly handle sql.Null* types by calling their
  Value() method automatically.

  Actual Behavior

  The viant/bigquery driver rejects sql.Null* types as query parameters, resulting in this error:

  googleapi: Error 400: Invalid query parameter type, invalid

  Reproduction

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
  	projectID := "your-project-id"
  	datasetID := "your-dataset"

  	os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "/path/to/credentials.json")

  	dsn := fmt.Sprintf("bigquery://%s/%s", projectID, datasetID)
  	db, err := sql.Open("bigquery", dsn)
  	if err != nil {
  		log.Fatal(err)
  	}
  	defer db.Close()

  	ctx := context.Background()

  	// Test 1: Plain bool value (works)
  	fmt.Println("Test 1: Plain bool value")
  	rows, err := db.QueryContext(ctx, "SELECT * FROM your_table WHERE bool_column = ?", true)
  	if err != nil {
  		fmt.Printf("  ERROR: %v\n", err)
  	} else {
  		rows.Close()
  		fmt.Println("  SUCCESS")
  	}

  	// Test 2: sql.NullBool (should work via driver.Valuer, but fails)
  	fmt.Println("\nTest 2: sql.NullBool")
  	nb := sql.NullBool{Bool: true, Valid: true}
  	rows, err = db.QueryContext(ctx, "SELECT * FROM your_table WHERE bool_column = ?", nb)
  	if err != nil {
  		fmt.Printf("  ERROR: %v\n", err)
  		fmt.Println("  ^ This should work because sql.NullBool implements driver.Valuer")
  	} else {
  		rows.Close()
  		fmt.Println("  SUCCESS")
  	}
  }

  Output:
  Test 1: Plain bool value
    SUCCESS

  Test 2: sql.NullBool
    ERROR: googleapi: Error 400: Invalid query parameter type, invalid, SQL: SELECT * FROM your_table WHERE bool_column = ?
    ^ This should work because sql.NullBool implements driver.Valuer

  Verification that sql.Null* implements driver.Valuer

  package main

  import (
  	"database/sql"
  	"fmt"
  )

  func main() {
  	nb := sql.NullBool{Bool: true, Valid: true}

  	// sql.NullBool implements driver.Valuer
  	val, err := nb.Value()
  	fmt.Printf("sql.NullBool.Value() returns: %v (type: %T), error: %v\n", val, val, err)
  	// Output: sql.NullBool.Value() returns: true (type: bool), error: <nil>
  }

  Impact

  This breaks compatibility with code that uses sql.Null* types for nullable parameters, which is a common pattern in Go
  database code. It also makes it harder to write generic database code that works across different SQL databases.

  Workaround

  Currently, users must manually unwrap sql.Null* types before passing them to queries:

  // Instead of:
  db.QueryContext(ctx, "SELECT * FROM table WHERE col = ?", nullableInt)

  // Must use:
  db.QueryContext(ctx, "SELECT * FROM table WHERE col = ?", nullableInt.Int64)

  This defeats the purpose of using sql.Null* types and makes code more fragile.

  Environment

  - viant/bigquery version: v0.4.0 (and likely others)
  - Go version: 1.23.4
  - OS: macOS (but likely affects all platforms)

  Suggested Fix

  The driver should check if a parameter implements driver.Valuer and call its Value() method before processing the parameter,
  similar to how other database drivers handle this case.
