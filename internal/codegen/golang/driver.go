package golang

import "github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"

func parseDriver(sqlPackage, engine string) opts.SQLDriver {
	switch sqlPackage {
	case opts.SQLPackagePGXV4:
		return opts.SQLDriverPGXV4
	case opts.SQLPackagePGXV5:
		return opts.SQLDriverPGXV5
	default:
		// When no specific package is specified, use engine-specific defaults
		switch engine {
		case "bigquery":
			return opts.SQLDriverViantBigQuery
		default:
			// PostgreSQL default
			return opts.SQLDriverLibPQ
		}
	}
}
