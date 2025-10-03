-- name: GetPaymentByID :one
SELECT id, ADQPSPName, ADQADQName, ADQGAmount, ADQGCurrency, ADQOpDate, created_at
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
WHERE id = @id;

-- name: ListPayments :many
SELECT id, ADQPSPName, ADQADQName, ADQGAmount, ADQGCurrency, ADQOpDate
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
ORDER BY ADQOpDate DESC
LIMIT @limit_count;

-- name: GetPaymentsByDateRange :many
SELECT id, ADQPSPName, ADQGAmount, ADQGCurrency, ADQOpDate, ADQNAmount, ADQNCurrency
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
WHERE ADQOpDate BETWEEN @start_date AND @end_date
ORDER BY ADQOpDate;

-- name: GetPaymentsByStore :many
SELECT id, ADQStore, ADQPSPName, ADQGAmount, ADQGCurrency, ADQOpDate
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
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
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
GROUP BY ADQPSPName
ORDER BY total_amount DESC;

-- name: GetPaymentsByAmountRange :many
SELECT id, ADQGAmount, ADQGCurrency, ADQPSPName, ADQOpDate
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
WHERE ADQGAmount BETWEEN @min_amount AND @max_amount
ORDER BY ADQGAmount DESC;

-- name: CountPaymentsByCurrency :many
SELECT ADQGCurrency, COUNT(*) as payment_count
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
WHERE ADQGCurrency IS NOT NULL
GROUP BY ADQGCurrency
ORDER BY payment_count DESC;

-- name: GetRecentPayments :many
SELECT id, ADQPSPName, ADQStore, ADQGAmount, ADQGCurrency, ADQOpDate, updated_at
FROM `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment`
WHERE deleted_at IS NULL
ORDER BY updated_at DESC
LIMIT 10;
