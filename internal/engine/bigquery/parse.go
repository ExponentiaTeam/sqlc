package bigquery

import (
	"errors"
	"fmt"
	"io"

	"github.com/goccy/go-zetasql"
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
	stmts, err := convertZetaSQLNode(zetaNode)
	if err != nil {
		return nil, err
	}

	return stmts, nil
}

// convertZetaSQLNode converts a ZetaSQL AST node to sqlc AST statements
// TODO: Implement full conversion logic for all statement types
func convertZetaSQLNode(node zetasql.ASTNode) ([]ast.Statement, error) {
	if node == nil {
		return nil, fmt.Errorf("nil ZetaSQL node")
	}

	// Get the node kind to determine statement type
	kind := node.Kind()

	// Basic skeleton for statement conversion
	// This will be expanded as we implement each statement type converter
	switch kind {
	case zetasql.QueryStatement:
		return convertQueryStatement(node)
	case zetasql.InsertStatement:
		return convertInsertStatement(node)
	case zetasql.UpdateStatement:
		return convertUpdateStatement(node)
	case zetasql.DeleteStatement:
		return convertDeleteStatement(node)
	default:
		return nil, fmt.Errorf("unsupported statement type: %s", kind)
	}
}

// convertQueryStatement converts a ZetaSQL query statement (SELECT) to sqlc AST
func convertQueryStatement(node zetasql.ASTNode) ([]ast.Statement, error) {
	// TODO: Implement SELECT statement conversion
	// This will involve walking the ZetaSQL AST and mapping to sqlc's AST structure
	return nil, fmt.Errorf("query statement conversion not yet implemented")
}

// convertInsertStatement converts a ZetaSQL INSERT statement to sqlc AST
func convertInsertStatement(node zetasql.ASTNode) ([]ast.Statement, error) {
	// TODO: Implement INSERT statement conversion
	return nil, fmt.Errorf("insert statement conversion not yet implemented")
}

// convertUpdateStatement converts a ZetaSQL UPDATE statement to sqlc AST
func convertUpdateStatement(node zetasql.ASTNode) ([]ast.Statement, error) {
	// TODO: Implement UPDATE statement conversion
	return nil, fmt.Errorf("update statement conversion not yet implemented")
}

// convertDeleteStatement converts a ZetaSQL DELETE statement to sqlc AST
func convertDeleteStatement(node zetasql.ASTNode) ([]ast.Statement, error) {
	// TODO: Implement DELETE statement conversion
	return nil, fmt.Errorf("delete statement conversion not yet implemented")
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
		Dash:      true,  // -- comment
		SlashStar: true,  // /* comment */
		Hash:      true,  // # comment (GoogleSQL specific)
	}
}
