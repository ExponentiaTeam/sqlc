package bigquery

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/goccy/go-zetasql"
	zetasqlast "github.com/goccy/go-zetasql/ast"
	"github.com/sqlc-dev/sqlc/internal/source"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/astutils"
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

		// Process the statement if we got one
		if zetaNode != nil {
			// Get location information from ZetaSQL AST node BEFORE conversion
			stmtLocation := 0
			stmtLen := len(sqlQuery)

			if locRange := zetaNode.ParseLocationRange(); locRange != nil {
				stmtEnd := locRange.End().ByteOffset()
				stmtStart := locRange.Start().ByteOffset()

				// ZetaSQL doesn't include comments in the statement location,
				// but sqlc needs the "-- name:" comment to identify the query.
				// Look for "-- name:" or "/* name:" before this statement
				precedingText := sqlQuery[0:stmtStart]
				nameCommentIdx := strings.LastIndex(precedingText, "-- name:")
				if nameCommentIdx == -1 {
					nameCommentIdx = strings.LastIndex(precedingText, "/* name:")
				}

				if nameCommentIdx >= 0 {
					// Found a name comment, include it in the statement
					stmtLocation = nameCommentIdx
				} else {
					stmtLocation = stmtStart
				}

				stmtLen = stmtEnd - stmtLocation
			}

			// Convert ZetaSQL AST to sqlc AST
			sqlcNode, err := convertStatement(zetaNode)
			if err != nil {
				if errors.Is(err, errSkip) {
					// Skip this statement but continue parsing
					if atEndOfInput {
						break
					}
					continue
				}
				return nil, err
			}

			// Renumber parameters sequentially (ZetaSQL may assign non-sequential numbers)
			renumberParameters(sqlcNode)

			// NOTE: We do NOT need to adjust locations because ZetaSQL returns locations
			// that are already relative to the full sqlQuery string (including comments).
			// adjustLocations(sqlcNode, locationOffset)

			// Wrap in RawStmt
			statements = append(statements, ast.Statement{
				Raw: &ast.RawStmt{
					Stmt:         sqlcNode,
					StmtLocation: stmtLocation,
					StmtLen:      stmtLen,
				},
			})
		}

		// Check for end of input AFTER processing the statement
		if atEndOfInput {
			break
		}
	}

	return statements, nil
}

// adjustLocations adjusts all location values in the AST by the given offset.
// This is needed because ZetaSQL's locations are relative to the SQL statement,
// but sqlc needs locations relative to the file (including preceding comments).
func adjustLocations(node ast.Node, offset int) {
	if offset == 0 {
		return
	}

	astutils.Walk(astutils.VisitorFunc(func(n ast.Node) {
		switch node := n.(type) {
		case *ast.ResTarget:
			// Location 0 is valid (start of statement), so don't skip it
			if node.Location >= 0 {
				node.Location += offset
			}
		case *ast.ColumnRef:
			if node.Location >= 0 {
				node.Location += offset
			}
		case *ast.ParamRef:
			if node.Location >= 0 {
				node.Location += offset
			}
		}
	}), node)
}

// renumberParameters renumbers all parameters in the AST sequentially (1, 2, 3...)
// This is needed because ZetaSQL may assign non-sequential numbers when mixing
// different parameter contexts (e.g., WHERE + LIMIT + OFFSET)
func renumberParameters(node ast.Node) {
	// Collect all parameter references with their locations
	type paramLoc struct {
		ref *ast.ParamRef
		loc int
	}
	var params []paramLoc

	// Walk the AST and collect all ParamRef nodes
	astutils.Walk(astutils.VisitorFunc(func(n ast.Node) {
		if ref, ok := n.(*ast.ParamRef); ok {
			params = append(params, paramLoc{ref: ref, loc: ref.Location})
		}
	}), node)

	// Sort by location to maintain order
	sort.Slice(params, func(i, j int) bool {
		return params[i].loc < params[j].loc
	})

	// Renumber sequentially
	for i, p := range params {
		p.ref.Number = i + 1
	}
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
	var selectStmt *ast.SelectStmt
	if selectNode, ok := queryExpr.(*zetasqlast.SelectNode); ok {
		selectStmt = convertSelectNode(selectNode)
	} else {
		// For other query expression types, return TODO for now
		selectStmt = &ast.SelectStmt{
			TargetList: &ast.List{},
			FromClause: &ast.List{},
		}
	}

	// Extract LIMIT and OFFSET from the QueryNode (not SelectNode)
	if limitOffset := query.LimitOffset(); limitOffset != nil {
		// Convert LIMIT
		if limitExpr := limitOffset.Limit(); limitExpr != nil {
			selectStmt.LimitCount = convertExpression(limitExpr)
		}

		// Convert OFFSET
		if offsetExpr := limitOffset.Offset(); offsetExpr != nil {
			selectStmt.LimitOffset = convertExpression(offsetExpr)
		}
	}

	// Extract ORDER BY from the QueryNode
	if orderBy := query.OrderBy(); orderBy != nil {
		selectStmt.SortClause = convertOrderBy(orderBy)
	}

	return selectStmt, nil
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

	// Convert VALUES rows (INSERT ... VALUES)
	if rows := node.Rows(); rows != nil {
		stmt.SelectStmt = convertInsertValuesRowList(rows)
	} else if query := node.Query(); query != nil {
		// Convert query (INSERT ... SELECT)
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

// convertInsertValuesRowList converts INSERT VALUES rows to a SELECT statement
// This is how sqlc represents VALUES: as a SELECT with value expressions
func convertInsertValuesRowList(node *zetasqlast.InsertValuesRowListNode) ast.Node {
	if node == nil {
		return nil
	}

	// Create a SELECT statement to represent the VALUES
	selectStmt := &ast.SelectStmt{
		TargetList: &ast.List{},
		ValuesLists: &ast.List{},
	}

	// Convert each row of values
	for _, row := range node.Rows() {
		if row != nil {
			rowList := &ast.List{}
			// Get the values from the row
			for _, value := range row.Values() {
				if value != nil {
					rowList.Items = append(rowList.Items, convertExpression(value))
				}
			}
			selectStmt.ValuesLists.Items = append(selectStmt.ValuesLists.Items, rowList)
		}
	}

	return selectStmt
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

	stmt := &ast.CreateTableStmt{
		IfNotExists: false,
		Name:        &ast.TableName{},
		Cols:        []*ast.ColumnDef{},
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
			stmt.Name.Name = parts[len(parts)-1]

			// Second-to-last part is dataset/schema name
			if len(parts) > 1 {
				stmt.Name.Schema = parts[len(parts)-2]
			}

			// First part could be project (catalog name)
			if len(parts) > 2 {
				stmt.Name.Catalog = parts[0]
			}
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
					var fullTypeName string
					isArray := false

					// Check if this is an ArrayColumnSchemaNode (ARRAY type)
					if arraySchema, ok := colSchema.(*zetasqlast.ArrayColumnSchemaNode); ok {
						// This is an ARRAY column
						isArray = true

						// Get the element type from the array
						if elementSchema := arraySchema.ElementSchema(); elementSchema != nil {
							// Element schema should be a SimpleColumnSchemaNode
							if simpleSchema, ok := elementSchema.(*zetasqlast.SimpleColumnSchemaNode); ok {
								if typeNameNode := simpleSchema.TypeName(); typeNameNode != nil {
									var elementTypeParts []string
									for _, name := range typeNameNode.Names() {
										if name != nil {
											elementTypeParts = append(elementTypeParts, name.Name())
										}
									}
									if len(elementTypeParts) > 0 {
										elementType := elementTypeParts[len(elementTypeParts)-1]
										fullTypeName = fmt.Sprintf("ARRAY<%s>", elementType)
									}
								}
							}
						}
					} else if simpleSchema, ok := colSchema.(*zetasqlast.SimpleColumnSchemaNode); ok {
						// This is a simple (non-array) type
						if typeNameNode := simpleSchema.TypeName(); typeNameNode != nil {
							var typeParts []string
							for _, name := range typeNameNode.Names() {
								if name != nil {
									typeParts = append(typeParts, name.Name())
								}
							}
							if len(typeParts) > 0 {
								fullTypeName = typeParts[len(typeParts)-1]
							}
						}
					}

					// Set the type name and array flag
					columnDef.TypeName.Name = fullTypeName
					columnDef.IsArray = isArray

					// Parse column constraints (NOT NULL, etc.)
					if attrs := colSchema.Attributes(); attrs != nil {
						for _, attr := range attrs.Values() {
							if _, ok := attr.(*zetasqlast.NotNullColumnAttributeNode); ok {
								// Set NOT NULL flag directly on ColumnDef
								columnDef.IsNotNull = true
							}
						}
					}
				}

				stmt.Cols = append(stmt.Cols, columnDef)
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
