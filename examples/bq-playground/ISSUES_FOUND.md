# BigQuery Engine - Issues Found During Testing

## Summary

While testing the playground application, we discovered several **critical bugs** in the BigQuery engine that prevent proper code generation. These are fundamental type-safety issues that defeat sqlc's core value proposition.

## Issues

### 1. ✅ FIXED: INSERT VALUES Parameters Not Extracted

**Status**: FIXED in `/Users/alfonso/exponentia/sqlc/internal/engine/bigquery/parse.go`

**Problem**: INSERT statements with VALUES clauses had 0 parameters extracted, while SELECT and UPDATE worked fine.

**Root Cause**: The `convertInsertStatement` function only handled `INSERT ... SELECT` statements, not `INSERT ... VALUES` statements.

**Fix**: Added `convertInsertValuesRowList()` function to convert VALUES rows to the AST.

**Test**: `TestParameterExtraction` now passes - all 4 parameters are found in INSERT statements.

**Files Changed**:
- `/Users/alfonso/exponentia/sqlc/internal/engine/bigquery/parse.go` (lines 276-322)

---

### 2. ❌ NOT FIXED: Parameters Not Mapped to Function Signatures

**Status**: NOT FIXED - Code generation issue

**Problem**: Even though parameters are now extracted correctly (test passes), the generated Go code still has **empty function signatures**:

```go
// WRONG - Generated code:
func (q *Queries) CreateUser(ctx context.Context) error {
    _, err := q.db.ExecContext(ctx, createUser)  // Missing parameters!
    return err
}

// CORRECT - Should be:
func (q *Queries) CreateUser(ctx context.Context, id int64, username string, email string, isActive bool) error {
    _, err := q.db.ExecContext(ctx, createUser, id, username, email, isActive)
    return err
}
```

**Root Cause**: The codegen (`internal/codegen/golang/`) needs to:
1. Match INSERT column names to table schema
2. Infer parameter types from column types
3. Generate function parameters in the correct order

**Impact**: ALL :exec queries (INSERT, UPDATE, DELETE with parameters) generate non-functional code.

---

### 3. ❌ NOT FIXED: BigQuery Driver Parameter Type Issues

**Status**: NOT FIXED - Driver compatibility issue

**Problem**: Using `viant/bigquery` driver, queries with `sql.Null*` parameters fail:

```
Error: googleapi: Error 400: Invalid query parameter type, invalid
```

**Affected Queries**:
- `ListProducts` - uses `sql.NullString` for category parameter
- `ListUserOrders` - uses `sql.NullInt64` for user_id parameter

**Root Cause**: The `viant/bigquery` driver may not properly handle `sql.Null*` wrapper types.

**Possible Solutions**:
1. Find a better BigQuery driver that handles sql.Null* types
2. Generate code that unwraps sql.Null* before passing to driver
3. Implement Option 2 (native BigQuery codegen) to bypass database/sql entirely

---

## Test Results from Playground

### ✅ Working
- List Users (LIMIT/OFFSET with int64 parameters)

### ❌ Failing
- **List Products**: Invalid query parameter type (sql.NullString)
- **List Orders**: Invalid query parameter type (sql.NullInt64)
- **Create User**: sql: expected 4 arguments, got 0 (missing parameters in generated code)
- **Create Product**: Same issue
- **Create Order**: Same issue

---

## What Needs To Be Fixed

### High Priority (Blocking)

1. **Parameter Type Inference** - Codegen must map INSERT column names → table schema → parameter types
2. **Function Signature Generation** - Include parameters in generated function signatures
3. **Parameter Passing** - Pass parameters to ExecContext/QueryContext

### Medium Priority

4. **sql.Null* Type Handling** - Either fix driver compatibility or change code generation strategy

### Future Enhancement

5. **Native BigQuery Codegen (Option 2)** - Generate code that uses `cloud.google.com/go/bigquery` directly instead of database/sql

---

## How To Reproduce

1. Run the playground: `cd examples/bq-playground && go run cmd/main.go`
2. Try "List Products" → Error: Invalid query parameter type
3. Try "Create User" (ID: 42, Username: test, Email: test@test.com) → Error: expected 4 arguments, got 0

---

## Next Steps

The parameter extraction is now working (Issue #1 fixed), but we need to fix the codegen to actually use those parameters. This requires changes in:

- `internal/codegen/golang/query.go` - Function signature generation
- `internal/codegen/golang/gen.go` - Parameter handling
- Possibly `internal/compiler/*.go` - Parameter type inference

This is a **fundamental feature gap** in the BigQuery engine - it can parse queries correctly but doesn't generate usable code.
