# BigQuery Engine - Root Cause Analysis & Fixes Needed

## Problem Statement

The BigQuery engine has three critical issues preventing production use:

1. **Parameter extraction from INSERT VALUES** ✅ FIXED
2. **Function signature generation for parameterized queries** ❌ NOT FIXED
3. **sql.Null* types incompatible with viant/bigquery driver** ❌ NOT FIXED

## Issue #1: INSERT VALUES Parameters ✅ FIXED

### Problem
INSERT statements with VALUES had 0 parameters extracted.

### Root Cause
`convertInsertStatement()` only handled `INSERT ... SELECT`, not `INSERT ... VALUES`.

### Fix Applied
Added `convertInsertValuesRowList()` function in `parse.go` (lines 294-322) to convert VALUES rows.

### Test Result
`TestParameterExtraction` now passes - all 4 INSERT parameters found.

---

## Issue #2: Empty Function Signatures ❌ CRITICAL

### Problem
Even though parameters are extracted, generated code has empty function signatures:

```go
// WRONG - Current output:
func (q *Queries) CreateUser(ctx context.Context) error {
    _, err := q.db.ExecContext(ctx, createUser)  // No parameters!
    return err
}

// CORRECT - Should be:
func (q *Queries) CreateUser(ctx context.Context, id int64, username string, email string, isActive bool) error {
    _, err := q.db.ExecContext(ctx, createUser, id, username, email, isActive)
    return err
}
```

### Root Cause
The codegen needs to:
1. Map INSERT column names to table schema columns
2. Infer parameter types from column types
3. Generate function parameters in order
4. Pass parameters to ExecContext

### Where to Fix
- `internal/codegen/golang/query.go` - Function signature generation
- `internal/compiler/*.go` - Parameter type inference from schema

### Impact
**ALL :exec queries with parameters are broken** (INSERT, UPDATE, DELETE)

---

## Issue #3: sql.Null* Type Incompatibility ❌ CRITICAL

### Problem
Queries fail with: `googleapi: Error 400: Invalid query parameter type, invalid`

### Affected Queries
- `ListProducts` - uses `sql.NullString` for category
- `ListUserOrders` - uses `sql.NullInt64` for user_id

### Root Cause Analysis

#### The Schema Says NOT NULL:
```sql
CREATE TABLE products (
    category STRING NOT NULL,  -- NOT NULL!
    ...
);
```

#### But sqlc Generates Nullable Types:
```go
func (q *Queries) ListProducts(ctx context.Context, category sql.NullString) ...
```

#### Why?
The BigQuery type mapping (`internal/codegen/golang/bigquery_type.go`) doesn't respect NOT NULL constraints.

### The Real Problem: Driver Incompatibility

The `viant/bigquery` driver doesn't properly handle `sql.Null*` wrapper types. It expects raw Go values.

### Solutions

#### Option A: Fix Type Mapping (Recommended)
Change BigQuery codegen to respect NOT NULL:

```go
// For NOT NULL columns, generate:
category string     // instead of sql.NullString

// For NULLABLE columns, still use:
description sql.NullString
```

**Files to modify:**
- `internal/codegen/golang/bigquery_type.go`
- Add NOT NULL constraint checking

#### Option B: Use a Different Driver
Find a BigQuery driver that properly implements sql.Null* support.

Candidates:
- `github.com/solcates/go-sql-bigquery`
- `github.com/go-gorm/bigquery`
- `github.com/timescale/bigquery-go-client`

#### Option C: Generate Native BigQuery Code (Future)
Skip database/sql entirely, generate code that uses `cloud.google.com/go/bigquery` directly.

---

## Recommended Fix Order

### 1. Fix Type Mapping (Issue #3) - HIGH PRIORITY
This fixes SELECT queries immediately.

**Action Items:**
- [ ] Modify `bigquery_type.go` to check NOT NULL constraints
- [ ] For NOT NULL columns, return plain Go types (string, int64, bool, etc.)
- [ ] For NULLABLE columns, return sql.Null* types
- [ ] Regenerate code
- [ ] Test: `go run cmd/main.go -products` should work

### 2. Fix Function Signatures (Issue #2) - HIGH PRIORITY
This fixes INSERT/UPDATE/DELETE queries.

**Action Items:**
- [ ] Trace through codegen to understand parameter handling
- [ ] Find where PostgreSQL/MySQL handle INSERT parameter inference
- [ ] Apply same logic to BigQuery
- [ ] Test: CreateUser should have 4 parameters

### 3. Add Comprehensive Tests - MEDIUM PRIORITY
Prevent regressions.

**Action Items:**
- [ ] Add codegen tests for INSERT with parameters
- [ ] Add codegen tests for NOT NULL vs NULLABLE columns
- [ ] Add integration tests with real BigQuery

---

## Testing Plan

### Current Test
```bash
cd examples/bq-playground
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/test_credentials.json

# Test each query type:
go run cmd/main.go -users      # Works (int64 params)
go run cmd/main.go -products   # Fails (sql.NullString param)
go run cmd/main.go -orders     # Fails (sql.NullInt64 param)
```

### After Fix #3 (Type Mapping)
All three should succeed.

### After Fix #2 (Function Signatures)
Create operations should work:
- CreateUser should accept 4 parameters
- CreateProduct should accept 7 parameters
- CreateOrder should accept 6 parameters

---

## Current Status

- ✅ Parser works correctly
- ✅ Parameter extraction works
- ✅ JOIN support works
- ✅ SELECT * expansion works
- ❌ Generated function signatures missing parameters
- ❌ Type mapping doesn't respect NOT NULL
- ❌ Driver doesn't handle sql.Null* types

**Bottom Line:** The engine can parse BigQuery SQL perfectly, but the codegen produces non-functional Go code.

---

## Next Steps

1. **Immediately**: Fix type mapping to respect NOT NULL constraints
2. **Then**: Fix function signature generation for parameterized :exec queries
3. **Finally**: Add comprehensive tests to prevent regressions

This will make the BigQuery engine production-ready with type-safe, working code generation.
