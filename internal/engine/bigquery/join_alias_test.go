//go:build bigquery

package bigquery

import (
	"testing"

	"github.com/goccy/go-zetasql"
)

func TestZetaSQLJoinAlias(t *testing.T) {
	sql := `SELECT o.id, p.name
FROM dataset.orders o
JOIN dataset.products p ON o.product_id = p.id`

	loc := zetasql.NewParseResumeLocation(sql)
	zetaNode, _, err := zetasql.ParseNextStatement(loc, nil)

	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	t.Logf("Root node type: %T", zetaNode)
	printNodeTree(t, zetaNode, 0)
}

func printNodeTree(t *testing.T, node interface{}, depth int) {
	if node == nil {
		return
	}

	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}

	t.Logf("%s%T", indent, node)

	// Try to access common node methods through reflection would be complex,
	// so let's just print what we can
}
