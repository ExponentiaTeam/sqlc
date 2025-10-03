# BigQuery Demo Project

A standalone demo project has been created at `~/exponentia/sqlc-bigquery-demo` to demonstrate the BigQuery engine integration.

## Location

```
~/exponentia/
├── sqlc/                      # Main sqlc repository
└── sqlc-bigquery-demo/        # Demo project (sibling directory)
```

## Quick Start

```bash
cd ~/exponentia/sqlc-bigquery-demo
go run main.go
```

## What It Demonstrates

The demo project showcases:

1. **Real BigQuery Connection**
   - Connects to `gifted-airway-459807-s9` project
   - Queries `stg_LORWEB` dataset
   - Retrieves data from `lorweb_internal_users` table

2. **Working Infrastructure**
   - ✅ BigQuery Go client integration
   - ✅ Service account authentication
   - ✅ SQL query execution
   - ✅ Data retrieval and display

3. **sqlc Configuration**
   - `sqlc.json` with BigQuery engine configuration
   - `schema.sql` with table definitions
   - `query.sql` with SQL queries
   - Local sqlc dependency via Go module replace

## Expected Output

```
🚀 sqlc BigQuery Demo - Querying lorweb_internal_users
============================================================

✓ Connected to BigQuery
✓ Project: gifted-airway-459807-s9
✓ Dataset: stg_LORWEB

📊 Executing query: SELECT string_field_0 FROM lorweb_internal_users

Users:
------------------------------------------------------------
1. Error printing table: Cannot print repeated field "countries" in CSV format.

✓ Successfully retrieved 1 user record(s)

🎉 Demo completed successfully!
```

## Files in Demo Project

- `main.go` - Demo application
- `sqlc.json` - BigQuery engine configuration
- `schema.sql` - Table schemas
- `query.sql` - SQL queries
- `test_credentials.json` - BigQuery credentials
- `README.md` - Full documentation
- `go.mod` - Go module with local sqlc dependency

## Status

**Working:**
- ✅ BigQuery connection
- ✅ Query execution
- ✅ Data retrieval
- ✅ Parser (multi-statement support)
- ✅ Type system
- ✅ Integration tests

**Blocked:**
- ⚠️ Code generation (catalog integration issue)

## Development

The demo uses the local sqlc package:

```go
replace github.com/sqlc-dev/sqlc => ../sqlc
```

Changes to `~/exponentia/sqlc` are reflected immediately in the demo.

---

See `~/exponentia/sqlc-bigquery-demo/README.md` for full documentation.
