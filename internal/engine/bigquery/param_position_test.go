//go:build bigquery

package bigquery

import (
	"fmt"
	"testing"

	"github.com/goccy/go-zetasql"
	zetasqlast "github.com/goccy/go-zetasql/ast"
)

func TestParameterPositions(t *testing.T) {
	sql := `SELECT * FROM t WHERE a = ? AND b = ? LIMIT ? OFFSET ?`

	loc := zetasql.NewParseResumeLocation(sql)
	node, _, err := zetasql.ParseNextStatement(loc, nil)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	// Walk the AST and find all ParameterExprNode
	var params []*zetasqlast.ParameterExprNode
	walkAST(node, func(n zetasqlast.Node) {
		if param, ok := n.(*zetasqlast.ParameterExprNode); ok {
			params = append(params, param)
		}
	})

	fmt.Printf("Found %d parameters:\n", len(params))
	for i, param := range params {
		fmt.Printf("  Param %d: Position()=%d, Name()=%v\n", i, param.Position(), param.Name())
	}
}

func walkAST(node zetasqlast.Node, fn func(zetasqlast.Node)) {
	if node == nil {
		return
	}
	fn(node)
	for i := 0; i < node.NumChildren(); i++ {
		walkAST(node.Child(i), fn)
	}
}
