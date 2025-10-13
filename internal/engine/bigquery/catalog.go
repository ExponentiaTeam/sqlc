//go:build bigquery

package bigquery

import "github.com/sqlc-dev/sqlc/internal/sql/catalog"

// toPointer converts an int to a pointer without a temporary
// variable at the call-site, and is used by the generated schemas
func toPointer(x int) *int {
	return &x
}

// NewCatalog creates a new BigQuery catalog with the standard
// INFORMATION_SCHEMA. BigQuery doesn't have a default schema like
// PostgreSQL's "public", so we use an empty default dataset name.
func NewCatalog() *catalog.Catalog {
	c := catalog.New("")
	c.Schemas = append(c.Schemas, genInformationSchema())
	c.SearchPath = []string{"INFORMATION_SCHEMA"}
	return c
}
