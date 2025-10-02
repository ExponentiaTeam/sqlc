package bigquery

import (
	"errors"
	"fmt"
	"io"

	"github.com/goccy/go-zetasql"
	zetasqlast "github.com/goccy/go-zetasql/ast"
	"github.com/sqlc-dev/sqlc/internal/source"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func NewParser() *Parser {
	return &Parser{}
}

type Parser struct {
}

var errSkip = errors.New("skip stmt")

// Parse parses BigQuery/GoogleSQL queries using ZetaSQL
func (p *Parser) Parse(r io.Reader) ([]ast.Statement, error) {
	contents, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	sqlQuery := string(contents)

	// Parse using ZetaSQL
	zetaNode, err := zetasql.ParseStatement(sqlQuery, nil)
	if err != nil {
		return nil, normalizeError(err)
	}

	// Convert ZetaSQL AST to sqlc AST
	sqlcNode, err := convertStatement(zetaNode)
	if err != nil {
		return nil, err
	}

	// Wrap in RawStmt
	return []ast.Statement{
		{
			Raw: &ast.RawStmt{
				Stmt:         sqlcNode,
				StmtLocation: 0,
				StmtLen:      len(sqlQuery),
			},
		},
	}, nil
}

// convertStatement converts a ZetaSQL AST statement node to sqlc AST
func convertStatement(node zetasqlast.StatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil ZetaSQL statement node")
	}

	// Type assert to specific statement types
	switch stmt := node.(type) {
	case *zetasqlast.QueryStatementNode:
		return convertQueryStatement(stmt)
	case *zetasqlast.InsertStatementNode:
		return convertInsertStatement(stmt)
	case *zetasqlast.UpdateStatementNode:
		return convertUpdateStatement(stmt)
	case *zetasqlast.DeleteStatementNode:
		return convertDeleteStatement(stmt)
	default:
		return nil, fmt.Errorf("unsupported statement type: %T", stmt)
	}
}

// convertQueryStatement converts a ZetaSQL query statement (SELECT) to sqlc AST
func convertQueryStatement(node *zetasqlast.QueryStatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil QueryStatementNode")
	}

	// Get the Query node from QueryStatement
	query := node.Query()
	if query == nil {
		return nil, fmt.Errorf("QueryStatementNode has no Query")
	}

	// Query can be a SelectNode or other query expressions
	queryExpr := query.QueryExpr()
	if queryExpr == nil {
		return nil, fmt.Errorf("Query has no QueryExpr")
	}

	// Type assert to SelectNode (most common case)
	if selectNode, ok := queryExpr.(*zetasqlast.SelectNode); ok {
		return convertSelectNode(selectNode), nil
	}

	// For other query expression types, return TODO for now
	return &ast.SelectStmt{
		TargetList: &ast.List{},
		FromClause: &ast.List{},
	}, nil
}

// convertInsertStatement converts a ZetaSQL INSERT statement to sqlc AST
func convertInsertStatement(node *zetasqlast.InsertStatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil InsertStatementNode")
	}

	stmt := &ast.InsertStmt{
		Cols:          &ast.List{},
		ReturningList: &ast.List{},
	}

	// Convert target table path
	if targetPath := node.TargetPath(); targetPath != nil {
		if pathExpr, ok := targetPath.(*zetasqlast.PathExpressionNode); ok {
			stmt.Relation = convertPathExpression(pathExpr).(*ast.RangeVar)
		}
	}

	// Convert column list
	if columnList := node.ColumnList(); columnList != nil {
		for i := 0; i < columnList.IdentifiersLength(); i++ {
			if identifier := columnList.Identifier(i); identifier != nil {
				stmt.Cols.Items = append(stmt.Cols.Items, &ast.ResTarget{
					Name: stringPtr(identifier.IdString()),
				})
			}
		}
	}

	// Convert query (SELECT part of INSERT ... SELECT)
	if query := node.Query(); query != nil {
		stmt.SelectStmt = convertNode(query)
	}

	// Convert RETURNING clause
	if returning := node.Returning(); returning != nil {
		if selectList := returning.SelectList(); selectList != nil {
			stmt.ReturningList = convertSelectList(selectList)
		}
	}

	return stmt, nil
}

// convertUpdateStatement converts a ZetaSQL UPDATE statement to sqlc AST
func convertUpdateStatement(node *zetasqlast.UpdateStatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil UpdateStatementNode")
	}

	stmt := &ast.UpdateStmt{
		Relations:     &ast.List{},
		TargetList:    &ast.List{},
		FromClause:    &ast.List{},
		ReturningList: &ast.List{},
	}

	// Convert target table path
	if targetPath := node.TargetPath(); targetPath != nil {
		if pathExpr, ok := targetPath.(*zetasqlast.PathExpressionNode); ok {
			stmt.Relations.Items = append(stmt.Relations.Items, convertPathExpression(pathExpr))
		}
	}

	// Convert UPDATE SET items
	if updateItems := node.UpdateItemList(); updateItems != nil {
		for i := 0; i < updateItems.UpdateItemsLength(); i++ {
			if updateItem := updateItems.UpdateItem(i); updateItem != nil {
				target := &ast.ResTarget{}

				// Get target column
				if setVal := updateItem.SetValue(); setVal != nil {
					if path := setVal.Path(); path != nil {
						if pathExpr, ok := path.(*zetasqlast.PathExpressionNode); ok {
							// Get column name from path
							if pathExpr.NamesLength() > 0 {
								name := pathExpr.Name(pathExpr.NamesLength() - 1)
								target.Name = stringPtr(name.IdString())
							}
						}
					}

					// Get value expression
					if expr := setVal.Value(); expr != nil {
						target.Val = convertExpression(expr)
					}
				}

				stmt.TargetList.Items = append(stmt.TargetList.Items, target)
			}
		}
	}

	// Convert WHERE clause
	if whereExpr := node.Where(); whereExpr != nil {
		stmt.WhereClause = convertExpression(whereExpr)
	}

	// Convert FROM clause
	if fromClause := node.FromClause(); fromClause != nil {
		stmt.FromClause = convertFromClause(fromClause)
	}

	// Convert RETURNING clause
	if returning := node.Returning(); returning != nil {
		if selectList := returning.SelectList(); selectList != nil {
			stmt.ReturningList = convertSelectList(selectList)
		}
	}

	return stmt, nil
}

// convertDeleteStatement converts a ZetaSQL DELETE statement to sqlc AST
func convertDeleteStatement(node *zetasqlast.DeleteStatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil DeleteStatementNode")
	}

	stmt := &ast.DeleteStmt{
		Relations:     &ast.List{},
		ReturningList: &ast.List{},
	}

	// Convert target table path
	if targetPath := node.TargetPath(); targetPath != nil {
		if pathExpr, ok := targetPath.(*zetasqlast.PathExpressionNode); ok {
			stmt.Relations.Items = append(stmt.Relations.Items, convertPathExpression(pathExpr))
		}
	}

	// Convert WHERE clause
	if whereExpr := node.Where(); whereExpr != nil {
		stmt.WhereClause = convertExpression(whereExpr)
	}

	// Convert RETURNING clause
	if returning := node.Returning(); returning != nil {
		if selectList := returning.SelectList(); selectList != nil {
			stmt.ReturningList = convertSelectList(selectList)
		}
	}

	return stmt, nil
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}

// normalizeError converts ZetaSQL errors to sqlc error format
func normalizeError(err error) error {
	// TODO: Parse ZetaSQL error messages and convert to sqlc format
	// Similar to postgresql's normalizeErr() function
	return fmt.Errorf("parse error: %w", err)
}

// CommentSyntax returns the comment syntax for GoogleSQL
// https://cloud.google.com/bigquery/docs/reference/standard-sql/lexical#comments
func (p *Parser) CommentSyntax() source.CommentSyntax {
	return source.CommentSyntax{
		Dash:      true, // -- comment
		SlashStar: true, // /* comment */
		Hash:      true, // # comment (GoogleSQL specific)
	}
}
