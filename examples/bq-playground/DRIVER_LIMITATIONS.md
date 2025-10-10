# BigQuery Driver Limitations and Workarounds

This document describes known limitations of the `viant/bigquery` driver and how sqlc works around them.

## 1. driver.Valuer Interface Not Respected

### The Problem

The `viant/bigquery` driver does not respect Go's `driver.Valuer` interface when processing query parameters. This means that standard `sql.Null*` types (like `sql.NullBool`, `sql.NullInt64`, etc.) cannot be passed directly as query parameters, even though they implement `driver.Valuer`.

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

## 4. Future Improvements

### Potential Driver Fix

The ideal solution would be for the `viant/bigquery` driver to properly implement the `driver.Valuer` interface contract. An issue has been filed with the driver maintainers.

### Alternative Drivers

If `driver.Valuer` support is critical for your use case, consider:
- Using BigQuery's native Go client library directly (not database/sql)
- Contributing a fix to the viant/bigquery driver
- Exploring alternative database/sql drivers for BigQuery

## References

- [Go database/sql driver.Valuer documentation](https://pkg.go.dev/database/sql/driver#Valuer)
- [viant/bigquery driver](https://github.com/viant/bigquery)
- [BigQuery data types](https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types)
