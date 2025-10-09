-- Test: Query table with digit-starting name
-- name: GetInvoicing :many
SELECT stg_LORWEB.`1Invoicing`.* FROM stg_LORWEB.`1Invoicing` ORDER BY id ASC LIMIT ?;

-- Test: Query with column containing spaces
-- name: GetInvoicingSums :one
SELECT
    SUM(`ITotal Ctd`) AS total_ctd,
    SUM(IAmountInTaxCurr) AS total_in_tax,
    SUM(IAmountExTaxCurr) AS total_ex_tax
FROM stg_LORWEB.`1Invoicing`
WHERE created_at >= ?;

-- Test: Long table name query
-- name: GetControlInvoices :many
SELECT stg_LORWEB.lor3_control_invoice_no_payment_cegid.* FROM stg_LORWEB.lor3_control_invoice_no_payment_cegid
WHERE Y21PDate >= ?
ORDER BY Y21PDate DESC
LIMIT ?;

-- Test: Query with WHERE on special column
-- name: GetInvoicingByCurrency :many
SELECT id, ICurrencyAccounting, IAmountInTax
FROM stg_LORWEB.`1Invoicing`
WHERE ICurrencyAccounting = ?
ORDER BY id;
