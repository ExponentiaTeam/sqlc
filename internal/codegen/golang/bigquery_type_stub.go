//go:build !bigquery

package golang

import (
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// bigqueryType is a stub that returns interface{} when BigQuery support is not compiled in.
// This function should never be called in practice because the engine check in engine.go
// will prevent BigQuery from being selected when built without the bigquery tag.
func bigqueryType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) string {
	// Fallback to interface{} - this should never be reached in practice
	// because NewCompiler in engine_nobigquery.go will error out before this is called
	return "interface{}"
}
