# BigQuery Driver Limitations and Workarounds

> **⚠️ IMPORTANT**: The original `viant/bigquery` driver has critical bugs. **Use the production-ready fork instead**: `github.com/exponentiateam/bigquery@v1.0.0-fork.rc1.1`
>
> See [DRIVER_CONFIGURATION.md](DRIVER_CONFIGURATION.md) for setup instructions.

This document describes known limitations of the original `viant/bigquery` driver and how sqlc works around them. Most issues are **fixed in the fork**.

## 1. driver.Valuer Interface Not Respected

**Status**: ✅ **FIXED in `exponentiateam/bigquery@v1.0.0-fork.rc1.1`**

### The Problem (Original viant/bigquery)

The original `viant/bigquery` driver does not respect Go's `driver.Valuer` interface when processing query parameters. This means that standard `sql.Null*` types (like `sql.NullBool`, `sql.NullInt64`, etc.) cannot be passed directly as query parameters, even though they implement `driver.Valuer`.

**Error message:**
```
googleapi: Error 400: Invalid query parameter type, invalid
```

### Why This Matters

According to Go's `database/sql` contract, when a parameter implements `driver.Valuer`, the driver should automatically call its `Value()` method to extract the underlying value. All standard `sql.Null*` types implement this interface:

```go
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
```

Other popular drivers (PostgreSQL's `lib/pq`, `pgx`, MySQL's `go-sql-driver/mysql`) correctly handle this interface automatically.

### sqlc's Workaround

sqlc automatically unwraps `sql.Null*` types when generating code for BigQuery. This workaround is **only applied for BigQuery** - PostgreSQL and MySQL code generation is not affected.

**Generated code for BigQuery:**

```go
// Nullable parameter - sqlc unwraps the value
func (q *Queries) SelectByOptionalInt(ctx context.Context, optionalInt sql.NullInt64) ([]User, error) {
    rows, err := q.db.QueryContext(ctx, selectByOptionalInt, optionalInt.Int64)  // ← .Int64 unwrapped
    // ...
}

// Required parameter - no unwrapping needed
func (q *Queries) SelectByRequiredInt(ctx context.Context, requiredInt int64) ([]User, error) {
    rows, err := q.db.QueryContext(ctx, selectByRequiredInt, requiredInt)  // ← plain value
    // ...
}
```

### Supported Type Unwrapping

sqlc unwraps the following `sql.Null*` types for BigQuery:

| Type | Unwrapped Field |
|------|----------------|
| `sql.NullBool` | `.Bool` |
| `sql.NullInt16` | `.Int16` |
| `sql.NullInt32` | `.Int32` |
| `sql.NullInt64` | `.Int64` |
| `sql.NullString` | `.String` |
| `sql.NullFloat64` | `.Float64` |
| `sql.NullTime` | `.Time` |
| `sql.NullByte` | `.Byte` |

### Important Considerations

#### NULL Value Handling

When passing a nullable parameter with `Valid=false`, sqlc will still pass the unwrapped zero value:

```go
// NULL value (Valid=false)
param := sql.NullInt64{Int64: 0, Valid: false}

// Generated code passes 0, not NULL
rows, err := q.db.QueryContext(ctx, query, param.Int64)  // Passes 0
```

**⚠️ This means you cannot use nullable parameters to filter by NULL values in WHERE clauses.**

If you need to search for NULL values, use a separate query:
```sql
-- Instead of: WHERE optional_field = ?
-- Use separate queries:
-- name: SelectByFieldNotNull :many
SELECT * FROM table WHERE optional_field = ?;

-- name: SelectByFieldNull :many
SELECT * FROM table WHERE optional_field IS NULL;
```

#### INSERT/UPDATE with NULL Values

For INSERT and UPDATE operations, to insert NULL values you must use `sql.Null*` types and ensure `Valid=false`:

```go
// Insert NULL value
_, err := q.InsertUser(ctx, InsertUserParams{
    Name: "Alice",
    Email: sql.NullString{String: "", Valid: false},  // Inserts NULL
})
```

The driver will receive the zero value (empty string), but BigQuery interprets it as NULL when appropriate.

## 2. Type Mapping Limitations

### NOT NULL Constraints

**Status: ✅ FIXED**

Earlier versions of sqlc ignored NOT NULL constraints in BigQuery schemas. This has been fixed - sqlc now correctly:
- Parses NOT NULL constraints from CREATE TABLE statements
- Generates plain Go types (like `bool`, `int64`, `string`) for NOT NULL columns
- Generates `sql.Null*` types only for nullable columns

## 3. Recommended Best Practices

### Use NOT NULL When Possible

Define columns as NOT NULL in your schema when they shouldn't be nullable:

```sql
CREATE TABLE users (
    id INT64 NOT NULL,           -- ✅ Generates: int64
    email STRING NOT NULL,        -- ✅ Generates: string
    phone STRING,                 -- ✅ Generates: sql.NullString
    is_active BOOL NOT NULL       -- ✅ Generates: bool
);
```

This gives you better type safety and avoids the unwrapping complexity.

### Avoid NULL in WHERE Clauses

Since nullable parameters with `Valid=false` don't translate to SQL NULL, avoid using them in WHERE clause equality checks:

```go
// ❌ DON'T DO THIS - won't work as expected
param := sql.NullInt64{Valid: false}
users, err := q.SelectByOptionalInt(ctx, param)  // Searches for 0, not NULL

// ✅ DO THIS - use a separate query
users, err := q.SelectWhereFieldIsNull(ctx)
```

### Be Explicit About NULL Handling

When designing your queries, be explicit about how NULL values should be handled:

```sql
-- ✅ Good: Explicit NULL handling
-- name: GetActiveUsers :many
SELECT * FROM users WHERE deleted_at IS NULL;

-- name: GetUsersByEmail :many
SELECT * FROM users WHERE email = ? AND deleted_at IS NULL;

-- ❌ Avoid: Relying on nullable parameters for NULL checks
-- name: GetUsersByDeletionDate :many
SELECT * FROM users WHERE deleted_at = ?;  -- Can't pass NULL effectively
```

## 4. Additional Fixed Issues in Fork

The `exponentiateam/bigquery` fork fixes several additional critical issues beyond `driver.Valuer`:

### ARRAY<INT64> Type Mismatch ✅ FIXED

**Original Issue**: Driver returned `[]int` instead of `[]int64`, causing scan errors:
```
sql: Scan error: unsupported Scan, storing driver.Value type []int into type *[]int64
```

**Fix**: Fork correctly returns `[]int64` for ARRAY<INT64> columns.

### NUMERIC Parameter Formatting ✅ FIXED

**Original Issue**: `*big.Rat.String()` returns fraction notation ("1000/1"), BigQuery expects decimal ("1000.00"):
```
googleapi: Error 400: Invalid BIGNUMERIC value: 1000/1
```

**Fix**: Fork implements proper `driver.Valuer` for `*big.Rat` with decimal formatting.

### Civil Time Support ✅ FIXED

**Original Issue**: No support for timezone-agnostic temporal types (DATE, TIME, DATETIME).

**Fix**: Fork supports `cloud.google.com/go/civil` types:
- DATE → `civil.Date`
- TIME → `civil.Time`
- DATETIME → `civil.DateTime`

See [VIANT_DRIVER_BUGS.md](/Users/alfonso/exponentia/sqlc/VIANT_DRIVER_BUGS.md) for detailed bug descriptions.

## 5. Migration to Fork

**Strongly Recommended**: Migrate to the production-ready fork.

See [DRIVER_CONFIGURATION.md](DRIVER_CONFIGURATION.md) for:
- Installation instructions
- Migration guide
- Complete type mapping reference
- Usage examples

## References

- **Production-Ready Fork**: https://github.com/exponentiateam/bigquery
- **Configuration Guide**: [DRIVER_CONFIGURATION.md](DRIVER_CONFIGURATION.md)
- **Bug Report**: [VIANT_DRIVER_BUGS.md](/Users/alfonso/exponentia/sqlc/VIANT_DRIVER_BUGS.md)
- [Go database/sql driver.Valuer documentation](https://pkg.go.dev/database/sql/driver#Valuer)
- [Original viant/bigquery driver](https://github.com/viant/bigquery)
- [BigQuery data types](https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types)
