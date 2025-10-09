-- name: GetTiendasBackticks :many
SELECT stg_LORWEB.lorweb_maestro_QTiendas.* FROM stg_LORWEB.lorweb_maestro_QTiendas WHERE (deleted_at IS NULL OR deleted_at < '0002-01-02') ORDER BY id ASC NULLS FIRST LIMIT ?;

-- name: GetInvoicingSums :one
SELECT SUM(`ITotal Ctd`) AS `ITotal Ctd`, SUM(IAmountInTaxCurr) AS IAmountInTaxCurr, SUM(IAmountExTaxCurr) AS IAmountExTaxCurr, SUM(IAmountInTax) AS IAmountInTax, SUM(IAmountExTax) AS IAmountExTax FROM `1Invoicing`;

-- name: GetInvoicing :many
SELECT `1Invoicing`.* FROM `1Invoicing` ORDER BY id ASC NULLS FIRST LIMIT ? OFFSET ?;

-- name: GetCurrencies :many
SELECT ICurrencyAccounting FROM `1Invoicing` GROUP BY ICurrencyAccounting;

-- name: GetInvoicingCoalesce :one
SELECT
    COALESCE(SUM(IAmountInTaxCurr), 0) as IAmountInTaxCurr,
    COALESCE(SUM(IAmountExTaxCurr), 0) as IAmountExTaxCurr,
    COALESCE(SUM(IAmountInTax), 0) as IAmountInTax,
    COALESCE(SUM(IAmountExTax), 0) as IAmountExTax,
    COALESCE(SUM(`ITotal Ctd`), 0) as ITotalCtd
FROM `1Invoicing`;

-- name: GetControlInvoice :many
SELECT lor3_control_invoice_no_payment_cegid.* FROM lor3_control_invoice_no_payment_cegid ORDER BY Y21PDate ASC NULLS FIRST LIMIT ?;

-- name: GetSummaryLor2 :many
SELECT lor2_table, year_month, total
FROM summary_lor2
WHERE year_month >= FORMAT_DATE('%Y-%m', DATE_SUB(CURRENT_DATE(), INTERVAL 24 MONTH))
ORDER BY lor2_table, year_month ASC;
