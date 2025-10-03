-- name: GetPaymentByID :one
SELECT id, ADQPSPName, ADQADQName, ADQGAmount, ADQGCurrency, ADQOpDate, created_at
FROM ADQPayment
WHERE id = @id;

-- name: ListPayments :many
SELECT id, ADQPSPName, ADQADQName, ADQGAmount, ADQGCurrency, ADQOpDate
FROM ADQPayment
ORDER BY ADQOpDate DESC
LIMIT @limit_count;

-- name: GetPaymentsByDateRange :many
SELECT id, ADQPSPName, ADQGAmount, ADQGCurrency, ADQOpDate, ADQNAmount, ADQNCurrency
FROM ADQPayment
WHERE ADQOpDate BETWEEN @start_date AND @end_date
ORDER BY ADQOpDate;

-- name: GetPaymentsByStore :many
SELECT id, ADQStore, ADQPSPName, ADQGAmount, ADQGCurrency, ADQOpDate
FROM ADQPayment
WHERE ADQStore = @store_name
ORDER BY ADQOpDate DESC;

-- name: GetPaymentStats :many
SELECT
    ADQPSPName,
    COUNT(*) as payment_count,
    SUM(ADQGAmount) as total_amount,
    AVG(ADQGAmount) as avg_amount,
    MIN(ADQOpDate) as first_payment,
    MAX(ADQOpDate) as last_payment
FROM ADQPayment
GROUP BY ADQPSPName
ORDER BY total_amount DESC;

-- name: GetPaymentsByAmountRange :many
SELECT id, ADQGAmount, ADQGCurrency, ADQPSPName, ADQOpDate
FROM ADQPayment
WHERE ADQGAmount BETWEEN @min_amount AND @max_amount
ORDER BY ADQGAmount DESC;

-- name: CountPaymentsByCurrency :many
SELECT ADQGCurrency, COUNT(*) as payment_count
FROM ADQPayment
WHERE ADQGCurrency IS NOT NULL
GROUP BY ADQGCurrency
ORDER BY payment_count DESC;

-- name: GetRecentPayments :many
SELECT id, ADQPSPName, ADQStore, ADQGAmount, ADQGCurrency, ADQOpDate, updated_at
FROM ADQPayment
WHERE deleted_at IS NULL
ORDER BY updated_at DESC
LIMIT 10;
