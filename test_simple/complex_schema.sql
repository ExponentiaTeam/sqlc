CREATE TABLE `1Invoicing` (
  id INT64,
  `ITotal Ctd` FLOAT64,
  IAmountInTaxCurr FLOAT64,
  IAmountExTaxCurr FLOAT64,
  IAmountInTax FLOAT64,
  IAmountExTax FLOAT64,
  ICurrencyAccounting STRING
);

CREATE TABLE lor3_control_invoice_no_payment_cegid (
  id INT64,
  Y21PDate DATE
);

CREATE TABLE summary_lor2 (
  lor2_table STRING,
  year_month STRING,
  total FLOAT64
);
