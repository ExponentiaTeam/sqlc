//go:build bigquery

// BigQuery INFORMATION_SCHEMA implementation
// Based on: https://cloud.google.com/bigquery/docs/information-schema-intro

package bigquery

import (
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/catalog"
)

var funcsInformationSchema = []*catalog.Function{}

func genInformationSchema() *catalog.Schema {
	s := &catalog.Schema{Name: "INFORMATION_SCHEMA"}
	s.Funcs = funcsInformationSchema
	s.Tables = []*catalog.Table{
		// SCHEMATA view
		{
			Rel: &ast.TableName{
				Schema: "INFORMATION_SCHEMA",
				Name:   "SCHEMATA",
			},
			Columns: []*catalog.Column{
				{
					Name: "catalog_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "schema_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "schema_owner",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "creation_time",
					Type: ast.TypeName{Name: "TIMESTAMP"},
				},
				{
					Name: "last_modified_time",
					Type: ast.TypeName{Name: "TIMESTAMP"},
				},
			},
		},
		// TABLES view
		{
			Rel: &ast.TableName{
				Schema: "INFORMATION_SCHEMA",
				Name:   "TABLES",
			},
			Columns: []*catalog.Column{
				{
					Name: "table_catalog",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "table_schema",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "table_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "table_type",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_insertable_into",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_typed",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "creation_time",
					Type: ast.TypeName{Name: "TIMESTAMP"},
				},
			},
		},
		// COLUMNS view
		{
			Rel: &ast.TableName{
				Schema: "INFORMATION_SCHEMA",
				Name:   "COLUMNS",
			},
			Columns: []*catalog.Column{
				{
					Name: "table_catalog",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "table_schema",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "table_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "column_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "ordinal_position",
					Type: ast.TypeName{Name: "INT64"},
				},
				{
					Name: "is_nullable",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "data_type",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_generated",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "generation_expression",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_stored",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_hidden",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_updatable",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_system_defined",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_partitioning_column",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "clustering_ordinal_position",
					Type: ast.TypeName{Name: "INT64"},
				},
			},
		},
		// TABLE_OPTIONS view (BigQuery-specific)
		{
			Rel: &ast.TableName{
				Schema: "INFORMATION_SCHEMA",
				Name:   "TABLE_OPTIONS",
			},
			Columns: []*catalog.Column{
				{
					Name: "table_catalog",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "table_schema",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "table_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "option_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "option_type",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "option_value",
					Type: ast.TypeName{Name: "STRING"},
				},
			},
		},
		// ROUTINES view (for functions and procedures)
		{
			Rel: &ast.TableName{
				Schema: "INFORMATION_SCHEMA",
				Name:   "ROUTINES",
			},
			Columns: []*catalog.Column{
				{
					Name: "specific_catalog",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "specific_schema",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "specific_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "routine_catalog",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "routine_schema",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "routine_name",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "routine_type",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "data_type",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "routine_body",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "routine_definition",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "external_language",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "is_deterministic",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "security_type",
					Type: ast.TypeName{Name: "STRING"},
				},
				{
					Name: "created",
					Type: ast.TypeName{Name: "TIMESTAMP"},
				},
				{
					Name: "last_altered",
					Type: ast.TypeName{Name: "TIMESTAMP"},
				},
			},
		},
	}
	return s
}
