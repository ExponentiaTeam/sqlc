# Testing strategy for BigQuery engine implementation


## Real BigQuery connection

We are going to use a real bigquery connection, credentials can be found in ./test_credentials.json

project: gifted-airway-459807-s9 
dataset: stg_LORWEB

1ADQPayment has 200 rows, and roles and user tables have very few rows but have ARRAY type and JSON datatypes.

The DDL of the tables are 

CREATE TABLE `gifted-airway-459807-s9`.stg_LORWEB.`1ADQPayment` (
	id STRING(65535),
	ADQPSPName STRING(65535),
	ADQADQName STRING(65535),
	ADQMerchanID STRING(65535),
	ADQMerchanCount STRING(65535),
	ADQStore STRING(65535),
	ADQPPOS STRING(65535),
	ADQOpDate TIMESTAMP,
	ADQTPaymentType STRING(65535),
	ADQMPaymentType STRING(65535),
	ADQMPaymentSupType STRING(65535),
	ADQMerchantrefnumb STRING(65535),
	ADQMerchantrefnumbEXT STRING(65535),
	ADQIDPSP STRING(65535),
	ADQIDPSP2 STRING(65535),
	ADQIDADQ STRING(65535),
	ADQIDADQ2 STRING(65535),
	ADQGAmount FLOAT64,
	ADQGCurrency STRING(65535),
	`ADQGExchange Rate` FLOAT64,
	ADQNAmount FLOAT64,
	ADQNCurrency STRING(65535),
	ADQDCC FLOAT64,
	ADQCommision FLOAT64,
	ADQFeeOp FLOAT64,
	ADQSchemeFees FLOAT64,
	ADQInterchange FLOAT64,
	ADQBach INT64,
	`ADQBooking Date` TIMESTAMP,
	ADQCombi STRING(65535),
	record_hash STRING(65535),
	created_at TIMESTAMP,
	updated_at TIMESTAMP,
	deleted_at TIMESTAMP,
	ADQTenderReference STRING(65535)
);

CREATE TABLE `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_roles (
	id STRING(65535) NOT NULL,
	name STRING(65535) NOT NULL,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	deleted_at TIMESTAMP,
	menus JSON(65535)
);

CREATE TABLE `gifted-airway-459807-s9`.stg_LORWEB.lorweb_internal_users (
	id STRING(65535) DEFAULT GENERATE_UUID(),
	created_at TIMESTAMP,
	updated_at TIMESTAMP,
	deleted_at TIMESTAMP,
	user_id STRING(65535),
	`role` STRING(65535),
	user_email STRING(65535),
	with_role STRING(37),
	countries ARRAY
);

