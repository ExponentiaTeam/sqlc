-- Real schema for lorweb_maestro_QTiendas
-- Using separate identifiers for dataset and table
CREATE TABLE stg_LORWEB.lorweb_maestro_QTiendas (
  id INT64,
  deleted_at TIMESTAMP
);

-- Table with name starting with a digit
CREATE TABLE stg_LORWEB.`1Invoicing` (
  id INT64,
  `ITotal Ctd` FLOAT64,
  IAmountInTaxCurr FLOAT64,
  IAmountExTaxCurr FLOAT64,
  IAmountInTax FLOAT64,
  IAmountExTax FLOAT64,
  ICurrencyAccounting STRING,
  created_at TIMESTAMP,
  updated_at TIMESTAMP
);

-- Long table name
CREATE TABLE stg_LORWEB.lor3_control_invoice_no_payment_cegid (
  id INT64,
  Y21PDate DATE,
  invoice_number STRING,
  amount FLOAT64
);
