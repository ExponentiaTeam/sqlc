# Testing New Queries

This guide shows you how to test different SQL queries and edge cases.

## Workflow

```
Write SQL → Generate Code → Copy to Playground → Run
```

## Step-by-Step Example

Let's add a new query to find expensive products.

### 1. Write the SQL Query

Edit `../../test_e2e/queries.sql` and add:

```sql
-- name: GetExpensiveProducts :many
SELECT id, name, price, category
FROM sqlce2etest.products
WHERE price > ? AND is_active = TRUE
ORDER BY price DESC
LIMIT ?;
```

### 2. Generate Go Code

```bash
cd ../../test_e2e
export GOOGLE_APPLICATION_CREDENTIALS=../test_credentials.json
../sqlc generate
```

### 3. Copy Generated Code

```bash
cp gen/*.go ../examples/bq-playground/db/
```

### 4. Use in Playground

Edit `cmd/main.go` and add to the menu:

```go
case 6: // New option: Expensive Products
    products, err := m.queries.GetExpensiveProducts(ctx,
        sql.NullString{String: "100", Valid: true},  // Min price
        sql.NullInt64{Int64: 10, Valid: true})       // Limit
    if err != nil {
        m.message = fmt.Sprintf("Error: %v", err)
        m.isError = true
        return m, nil
    }
    // Display products...
```

### 5. Test!

```bash
go run cmd/main.go
```

## Query Types to Test

### 1. Basic SELECT with WHERE
```sql
-- name: GetActiveUsers :many
SELECT * FROM sqlce2etest.users
WHERE is_active = TRUE;
```

### 2. Aggregations
```sql
-- name: CountProductsByCategory :many
SELECT category, COUNT(*) as count
FROM sqlce2etest.products
GROUP BY category;
```

### 3. Multiple JOINs
```sql
-- name: GetOrderDetails :one
SELECT
    o.id,
    u.username,
    p.name as product_name,
    o.quantity,
    o.total_price
FROM sqlce2etest.orders o
JOIN sqlce2etest.users u ON o.user_id = u.id
JOIN sqlce2etest.products p ON o.product_id = p.id
WHERE o.id = ?;
```

### 4. Subqueries
```sql
-- name: GetUsersWithOrders :many
SELECT * FROM sqlce2etest.users
WHERE id IN (
    SELECT DISTINCT user_id
    FROM sqlce2etest.orders
);
```

### 5. CASE Statements
```sql
-- name: GetProductsWithPriceCategory :many
SELECT
    id,
    name,
    price,
    CASE
        WHEN price < 50 THEN 'Budget'
        WHEN price < 200 THEN 'Mid-range'
        ELSE 'Premium'
    END as price_category
FROM sqlce2etest.products;
```

### 6. Date Functions
```sql
-- name: GetRecentOrders :many
SELECT * FROM sqlce2etest.orders
WHERE created_at > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
ORDER BY created_at DESC;
```

### 7. LEFT JOIN (to include nulls)
```sql
-- name: GetAllUsersWithOrderCount :many
SELECT
    u.id,
    u.username,
    COUNT(o.id) as order_count
FROM sqlce2etest.users u
LEFT JOIN sqlce2etest.orders o ON u.id = o.user_id
GROUP BY u.id, u.username;
```

### 8. UNION
```sql
-- name: GetAllProductAndUserNames :many
SELECT name as item_name, 'product' as type FROM sqlce2etest.products
UNION ALL
SELECT username as item_name, 'user' as type FROM sqlce2etest.users;
```

### 9. Window Functions
```sql
-- name: GetProductRankByPrice :many
SELECT
    id,
    name,
    price,
    RANK() OVER (ORDER BY price DESC) as price_rank
FROM sqlce2etest.products;
```

### 10. CTEs (Common Table Expressions)
```sql
-- name: GetTopSpenders :many
WITH user_totals AS (
    SELECT
        user_id,
        SUM(total_price) as total_spent
    FROM sqlce2etest.orders
    GROUP BY user_id
)
SELECT
    u.username,
    ut.total_spent
FROM user_totals ut
JOIN sqlce2etest.users u ON ut.user_id = u.id
ORDER BY ut.total_spent DESC
LIMIT ?;
```

## Edge Cases to Test

### NULL Handling
```sql
-- name: GetProductsWithDescription :many
SELECT id, name, description
FROM sqlce2etest.products
WHERE description IS NOT NULL;
```

### Empty Results
```sql
-- name: GetOrdersByStatus :many
SELECT * FROM sqlce2etest.orders
WHERE status = ?;  -- Try with non-existent status
```

### Large Result Sets
```sql
-- name: GetAllProducts :many
SELECT * FROM sqlce2etest.products
LIMIT ?;  -- Try with various limits
```

### Complex WHERE Clauses
```sql
-- name: SearchProducts :many
SELECT * FROM sqlce2etest.products
WHERE
    (name LIKE ? OR description LIKE ?)
    AND price BETWEEN ? AND ?
    AND is_active = TRUE
ORDER BY price ASC;
```

## Testing Checklist

For each new query, verify:

- [ ] **Parses without errors** - `sqlc generate` succeeds
- [ ] **Generates correct types** - Check `db/queries.sql.go`
- [ ] **Parameters work** - Positional `?` params handled correctly
- [ ] **NULL handling** - `sql.Null*` types used appropriately
- [ ] **JOINs resolve** - Table aliases work
- [ ] **SELECT * expands** - All columns included
- [ ] **Result types** - `:one` vs `:many` vs `:exec`
- [ ] **Compiles** - `go build` succeeds
- [ ] **Runtime works** - Actually executes against BigQuery

## Debugging Tips

### View Generated SQL
The generated code includes the SQL as a constant:
```go
const getExpensiveProducts = `-- name: GetExpensiveProducts :many
SELECT id, name, price, category
FROM sqlce2etest.products
WHERE price > ? AND is_active = TRUE
ORDER BY price DESC
LIMIT ?
`
```

### Check Parameter Order
Look at the function signature:
```go
func (q *Queries) GetExpensiveProducts(
    ctx context.Context,
    price sql.NullString,    // First ?
    limit sql.NullInt64,     // Second ?
) ([]GetExpensiveProductsRow, error)
```

### Verify Column Mappings
Check the row struct:
```go
type GetExpensiveProductsRow struct {
    ID       sql.NullInt64  `json:"id"`
    Name     sql.NullString `json:"name"`
    Price    sql.NullString `json:"price"`
    Category sql.NullString `json:"category"`
}
```

## Quick Test Template

Use this template for quick testing:

```go
// In cmd/main.go, add temporary code:
func quickTest(queries *db.Queries) {
    ctx := context.Background()

    // Test your query here
    results, err := queries.YourNewQuery(ctx, /* params */)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }

    fmt.Printf("Results: %+v\n", results)
}
```

Then in `main()`:
```go
p := tea.NewProgram(initialModel())
// quickTest(initialModel().queries)  // Uncomment to test
if _, err := p.Run(); err != nil {
    // ...
}
```

## Performance Testing

Test with larger datasets:

```sql
-- Insert bulk data
INSERT INTO sqlce2etest.products
SELECT
    i as id,
    CONCAT('Product ', CAST(i AS STRING)) as name,
    'Sample description' as description,
    CAST(RAND() * 1000 AS NUMERIC) as price,
    CAST(RAND() * 100 AS INT64) as stock_quantity,
    'Category' as category,
    true as is_active,
    CURRENT_TIMESTAMP() as created_at,
    CURRENT_TIMESTAMP() as updated_at
FROM UNNEST(GENERATE_ARRAY(1, 1000)) as i;
```

Then test queries with LIMIT and OFFSET.

## Common Issues

### "Column not found"
- Check table schema matches query
- Verify dataset name in query

### "Type mismatch"
- Check BigQuery type → Go type mapping
- Use appropriate `sql.Null*` types

### "Alias not resolved"
- Ensure JOIN alias fix is in place
- Check `convertTablePathExpression` in `convert.go`

### "SELECT * doesn't expand"
- Verify location fix in `convertSelectColumn`
- Check `StarNode` location is set

---

Happy testing! 🧪 Try breaking things - that's how we find and fix edge cases!
