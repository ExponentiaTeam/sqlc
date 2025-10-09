# BigQuery Playground - Recent Changes

## What Changed

Updated the playground to use a proper BigQuery database/sql driver instead of a custom adapter.

### Before
- Used `cloud.google.com/go/bigquery` with a custom wrapper
- The wrapper had stub implementations that returned errors
- **Error**: "QueryContext not fully implemented"

### After
- Uses `github.com/viant/bigquery` driver
- Proper `database/sql` implementation
- Works seamlessly with sqlc-generated code

## Files Modified

1. **`cmd/main.go`**
   - Added import: `_ "github.com/viant/bigquery"`
   - Updated connection code to use DSN: `bigquery://projectID/datasetID`
   - Removed custom `bigQueryDB` adapter struct
   - Now uses standard `sql.Open("bigquery", dsn)`

2. **`go.mod`**
   - Removed: `cloud.google.com/go/bigquery v1.59.1`
   - Added: `github.com/viant/bigquery v0.4.0`

3. **`README.md`**
   - Added "How It Works" section explaining the driver approach
   - Updated documentation to mention viant/bigquery

## Testing Instructions

Once you have Go in your PATH, test with:

```bash
# Make sure credentials are set
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/test_credentials.json

# Install dependencies
cd examples/bq-playground
go mod tidy

# Build
go build ./cmd/main.go

# Run
./main
# or
go run cmd/main.go
```

## Expected Behavior

- **List Users** should now work and show users from the database
- **List Products** should work
- **List Orders** should work with JOIN query
- All read operations should return real data from BigQuery

## Next Steps

After verifying this works, we can:
1. Add native BigQuery code generation option (Option 2 from our discussion)
2. Add a flag like `--bigquery-native` to sqlc generate command
3. Implement a separate codegen that uses `bigquery.Client` directly instead of `database/sql`

## Architecture Note

**Current Approach (Option 1)**:
```
SQL Query → sqlc (parser) → database/sql code → viant/bigquery driver → BigQuery
```

**Future Approach (Option 2)**:
```
SQL Query → sqlc (parser) → BigQuery-native code → cloud.google.com/go/bigquery → BigQuery
```

Option 2 would eliminate the driver layer and generate code that uses BigQuery's native API directly, which would be more efficient and idiomatic.
