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

	// Use ParseResumeLocation to parse multiple statements
	loc := zetasql.NewParseResumeLocation(sqlQuery)
	var statements []ast.Statement

	for {
		zetaNode, atEndOfInput, err := zetasql.ParseNextStatement(loc, nil)
		if err != nil {
			return nil, normalizeError(err)
		}

		if atEndOfInput {
			break
		}

		if zetaNode == nil {
			continue
		}

		// Convert ZetaSQL AST to sqlc AST
		sqlcNode, err := convertStatement(zetaNode)
		if err != nil {
			if errors.Is(err, errSkip) {
				continue
			}
			return nil, err
		}

		// Wrap in RawStmt
		statements = append(statements, ast.Statement{
			Raw: &ast.RawStmt{
				Stmt:         sqlcNode,
				StmtLocation: 0,
				StmtLen:      len(sqlQuery),
			},
		})
	}

	return statements, nil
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
	case *zetasqlast.CreateTableStatementNode:
		return convertCreateTableStatement(stmt)
	case *zetasqlast.AlterTableStatementNode:
		return convertAlterTableStatement(stmt)
	case *zetasqlast.DropStatementNode:
		return convertDropStatement(stmt)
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
		for _, identifier := range columnList.Identifiers() {
			if identifier != nil {
				stmt.Cols.Items = append(stmt.Cols.Items, &ast.ResTarget{
					Name: stringPtr(identifier.Name()),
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
		for _, updateItem := range updateItems.UpdateItems() {
			if updateItem != nil {
				target := &ast.ResTarget{}

				// Get target column
				if setVal := updateItem.SetValue(); setVal != nil {
					if path := setVal.Path(); path != nil {
						if pathExpr, ok := path.(*zetasqlast.PathExpressionNode); ok {
							// Get column name from path
							names := pathExpr.Names()
							if len(names) > 0 {
								name := names[len(names)-1]
								target.Name = stringPtr(name.Name())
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

// convertCreateTableStatement converts CREATE TABLE DDL statement
func convertCreateTableStatement(node *zetasqlast.CreateTableStatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil CreateTableStatementNode")
	}

	stmt := &ast.CreateStmt{
		Relation:    &ast.RangeVar{},
		TableElts:   &ast.List{},
		Constraints: &ast.List{},
		Options:     &ast.List{},
	}

	// Parse table name (with project.dataset.table support)
	if namePath := node.Name(); namePath != nil {
		var parts []string
		for _, name := range namePath.Names() {
			if name != nil {
				parts = append(parts, name.Name())
			}
		}
		if len(parts) > 0 {
			// Last part is table name
			tableName := parts[len(parts)-1]
			stmt.Relation.Relname = &tableName

			// Second-to-last part is dataset/schema name
			if len(parts) > 1 {
				schemaName := parts[len(parts)-2]
				stmt.Relation.Schemaname = &schemaName
			}

			// First part could be project (not used in AST, but parsed)
			// BigQuery format: project.dataset.table
		}
	}

	// Parse IF NOT EXISTS
	if node.IsIfNotExists() {
		stmt.IfNotExists = true
	}

	// Parse column definitions
	if tableElementList := node.TableElementList(); tableElementList != nil {
		for _, element := range tableElementList.Elements() {
			if colDef, ok := element.(*zetasqlast.ColumnDefinitionNode); ok {
				columnDef := &ast.ColumnDef{
					Colname:     "",
					TypeName:    &ast.TypeName{},
					Constraints: &ast.List{},
				}

				// Get column name
				if colName := colDef.Name(); colName != nil {
					name := colName.Name()
					columnDef.Colname = name
				}

				// Get column type
				if colSchema := colDef.Schema(); colSchema != nil {
					// TODO: Implement proper type conversion from ZetaSQL to sqlc types
					// For now, use a placeholder
					columnDef.TypeName.Name = "TEXT" // Placeholder
				}

				stmt.TableElts.Items = append(stmt.TableElts.Items, columnDef)
			}
		}
	}

	return stmt, nil
}

// convertAlterTableStatement converts ALTER TABLE DDL statement
func convertAlterTableStatement(node *zetasqlast.AlterTableStatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil AlterTableStatementNode")
	}

	// For now, return a minimal implementation
	// ALTER TABLE statements are less critical for code generation
	stmt := &ast.AlterTableStmt{
		Relation: &ast.RangeVar{},
		Cmds:     &ast.List{},
	}

	// Parse table name
	if namePath := node.Path(); namePath != nil {
		var parts []string
		for _, name := range namePath.Names() {
			if name != nil {
				parts = append(parts, name.Name())
			}
		}
		if len(parts) > 0 {
			tableName := parts[len(parts)-1]
			stmt.Relation.Relname = &tableName

			if len(parts) > 1 {
				schemaName := parts[len(parts)-2]
				stmt.Relation.Schemaname = &schemaName
			}
		}
	}

	// TODO: Parse ALTER actions (ADD COLUMN, DROP COLUMN, etc.)
	// For now, minimal implementation to allow parsing

	return stmt, nil
}

// convertDropStatement converts DROP statement (TABLE, VIEW, etc.)
func convertDropStatement(node *zetasqlast.DropStatementNode) (ast.Node, error) {
	if node == nil {
		return nil, fmt.Errorf("nil DropStatementNode")
	}

	// Check what type of object is being dropped
	if node.IsIfExists() {
		// Handle IF EXISTS
	}

	// For now, return a minimal DROP TABLE statement
	stmt := &ast.DropTableStmt{
		Tables:   []*ast.TableName{},
		IfExists: node.IsIfExists(),
	}

	// Parse table name
	if namePath := node.Name(); namePath != nil {
		var parts []string
		for _, name := range namePath.Names() {
			if name != nil {
				parts = append(parts, name.Name())
			}
		}
		if len(parts) > 0 {
			tableName := &ast.TableName{
				Name: parts[len(parts)-1],
			}

			if len(parts) > 1 {
				tableName.Schema = parts[len(parts)-2]
			}

			if len(parts) > 2 {
				tableName.Catalog = parts[0]
			}

			stmt.Tables = append(stmt.Tables, tableName)
		}
	}

	return stmt, nil
}
