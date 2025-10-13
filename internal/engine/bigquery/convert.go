//go:build bigquery

package bigquery

import (
	"fmt"

	zetasqlast "github.com/goccy/go-zetasql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// BigQueryTypeMapping maps BigQuery/GoogleSQL types to internal AST types
// Reference: https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types
var BigQueryTypeMapping = map[string]string{
	// Numeric types
	"INT64":      "INT64",
	"INTEGER":    "INT64", // Alias for INT64
	"INT":        "INT64", // Alias for INT64
	"SMALLINT":   "INT64", // Alias for INT64
	"BIGINT":     "INT64", // Alias for INT64
	"TINYINT":    "INT64", // Alias for INT64
	"BYTEINT":    "INT64", // Alias for INT64
	"NUMERIC":    "NUMERIC",
	"DECIMAL":    "NUMERIC", // Alias for NUMERIC
	"BIGNUMERIC": "BIGNUMERIC",
	"BIGDECIMAL": "BIGNUMERIC", // Alias for BIGNUMERIC
	"FLOAT64":    "FLOAT64",
	"FLOAT":      "FLOAT64", // Alias for FLOAT64

	// Boolean
	"BOOL":    "BOOL",
	"BOOLEAN": "BOOL", // Alias for BOOL

	// String types
	"STRING": "STRING",
	"BYTES":  "BYTES",

	// Date and time types
	"DATE":      "DATE",
	"DATETIME":  "DATETIME",
	"TIME":      "TIME",
	"TIMESTAMP": "TIMESTAMP",

	// Geography
	"GEOGRAPHY": "GEOGRAPHY",

	// JSON
	"JSON": "JSON",

	// INTERVAL
	"INTERVAL": "INTERVAL",
}

// ConvertBigQueryType converts a BigQuery type name to an internal type representation
func ConvertBigQueryType(typeName string) (*ast.TypeName, error) {
	// Check if it's a known type
	if internalType, ok := BigQueryTypeMapping[typeName]; ok {
		return &ast.TypeName{
			Name: internalType,
		}, nil
	}

	// Check for ARRAY types
	// Arrays are declared as ARRAY<TYPE> or just ARRAY
	if typeName == "ARRAY" || (len(typeName) > 5 && typeName[:5] == "ARRAY") {
		return &ast.TypeName{
			Name: "ARRAY",
			// TODO: Parse the element type from ARRAY<TYPE> and store properly
			// Note: Array handling will need to be implemented when parser is ready
		}, nil
	}

	// Check for STRUCT types
	// Structs are declared as STRUCT<field1 TYPE1, field2 TYPE2, ...> or just STRUCT
	if typeName == "STRUCT" || (len(typeName) > 6 && typeName[:6] == "STRUCT") {
		return &ast.TypeName{
			Name: "STRUCT",
			// TODO: Parse struct fields
		}, nil
	}

	// Check for parameterized types like STRING(100)
	// For now, just return the base type
	// TODO: Parse and store the parameter

	return nil, fmt.Errorf("unknown BigQuery type: %s", typeName)
}

// IsArrayType checks if a type is an ARRAY type
func IsArrayType(typeName *ast.TypeName) bool {
	return typeName != nil && typeName.Name == "ARRAY"
}

// IsStructType checks if a type is a STRUCT type
func IsStructType(typeName *ast.TypeName) bool {
	return typeName != nil && typeName.Name == "STRUCT"
}

// GetBaseType returns the base type name without parameters
// For example, STRING(100) returns "STRING", ARRAY<INT64> returns "ARRAY"
func GetBaseType(fullTypeName string) string {
	// Simple implementation - just find the first < or (
	for i, ch := range fullTypeName {
		if ch == '<' || ch == '(' {
			return fullTypeName[:i]
		}
	}
	return fullTypeName
}

// Node conversion functions for ZetaSQL AST to sqlc AST

// convertNode is the main dispatcher for converting any ZetaSQL node to sqlc node
func convertNode(node zetasqlast.Node) ast.Node {
	if node == nil {
		return nil
	}

	switch n := node.(type) {
	case *zetasqlast.SelectNode:
		return convertSelectNode(n)
	case *zetasqlast.SelectListNode:
		return convertSelectList(n)
	case *zetasqlast.SelectColumnNode:
		return convertSelectColumn(n)
	case *zetasqlast.FromClauseNode:
		return convertFromClause(n)
	case *zetasqlast.WhereClauseNode:
		return convertWhereClause(n)
	case *zetasqlast.JoinNode:
		return convertJoinNode(n)
	case *zetasqlast.TablePathExpressionNode:
		return convertTablePathExpression(n)
	case *zetasqlast.PathExpressionNode:
		return convertPathExpression(n)
	case *zetasqlast.IdentifierNode:
		return convertIdentifier(n)
	case zetasqlast.ExpressionNode:
		return convertExpression(n)
	default:
		// For unsupported node types, return a TODO node
		return &ast.TODO{}
	}
}

// convertSelectNode converts a ZetaSQL SelectNode to sqlc SelectStmt
func convertSelectNode(node *zetasqlast.SelectNode) *ast.SelectStmt {
	if node == nil {
		return nil
	}

	stmt := &ast.SelectStmt{
		TargetList: &ast.List{},
		FromClause: &ast.List{},
	}

	// Convert SELECT list (columns)
	if selectList := node.SelectList(); selectList != nil {
		stmt.TargetList = convertSelectList(selectList)
	}

	// Convert FROM clause
	if fromClause := node.FromClause(); fromClause != nil {
		stmt.FromClause = convertFromClause(fromClause)
	}

	// Convert WHERE clause
	if whereClause := node.WhereClause(); whereClause != nil {
		stmt.WhereClause = convertWhereClause(whereClause)
	}

	// Convert GROUP BY
	if groupBy := node.GroupBy(); groupBy != nil {
		stmt.GroupClause = convertGroupBy(groupBy)
	}

	// Convert HAVING
	if having := node.Having(); having != nil {
		stmt.HavingClause = convertHaving(having)
	}

	// Convert DISTINCT
	if node.Distinct() {
		stmt.DistinctClause = &ast.List{Items: []ast.Node{&ast.TODO{}}}
	}

	return stmt
}

// convertSelectList converts SELECT column list
func convertSelectList(node *zetasqlast.SelectListNode) *ast.List {
	if node == nil {
		return &ast.List{}
	}

	list := &ast.List{}
	for _, col := range node.Columns() {
		if col != nil {
			list.Items = append(list.Items, convertSelectColumn(col))
		}
	}
	return list
}

// convertDotStar converts a qualified star expression (e.g., table.*, schema.table.*)
func convertDotStar(node *zetasqlast.DotStarNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	// Get location from ZetaSQL node - this is the location of the `.*` part
	var location int
	if locRange := node.ParseLocationRange(); locRange != nil {
		location = locRange.Start().ByteOffset()
	}

	// Extract the path (table/schema qualifier)
	pathExpr := node.Expr()
	if pathExpr == nil {
		// Fallback to unqualified star
		return &ast.ColumnRef{
			Fields: &ast.List{
				Items: []ast.Node{&ast.A_Star{}},
			},
			Location: location,
		}
	}

	// Get the location of the path expression (the beginning of the qualified star)
	if pathLocRange := pathExpr.ParseLocationRange(); pathLocRange != nil {
		location = pathLocRange.Start().ByteOffset()
	}

	// Convert path expression to get table qualifier
	// For stg_LORWEB.lorweb_maestro_QTiendas.*, this should give us the path parts
	if pe, ok := pathExpr.(*zetasqlast.PathExpressionNode); ok {
		// Build Fields list: [schema, table, A_Star] or [table, A_Star]
		fields := &ast.List{Items: []ast.Node{}}

		// Add each path component as a String node
		for _, name := range pe.Names() {
			if name != nil {
				fields.Items = append(fields.Items, &ast.String{Str: name.Name()})
			}
		}

		// Add the star at the end
		fields.Items = append(fields.Items, &ast.A_Star{})

		return &ast.ColumnRef{
			Fields:   fields,
			Location: location,
		}
	}

	// Fallback
	return &ast.ColumnRef{
		Fields: &ast.List{
			Items: []ast.Node{&ast.A_Star{}},
		},
		Location: location,
	}
}

// convertSelectColumn converts a SELECT column
func convertSelectColumn(node *zetasqlast.SelectColumnNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	target := &ast.ResTarget{}

	// Convert the expression
	if expr := node.Expression(); expr != nil {
		// Check if this is SELECT * (unqualified star)
		if starNode, ok := expr.(*zetasqlast.StarNode); ok {
			// Create a ColumnRef with A_Star for SELECT *
			columnRef := &ast.ColumnRef{
				Fields: &ast.List{
					Items: []ast.Node{&ast.A_Star{}},
				},
			}
			// Get location from ZetaSQL node
			if locRange := starNode.ParseLocationRange(); locRange != nil {
				columnRef.Location = locRange.Start().ByteOffset()
			}
			target.Val = columnRef
			target.Location = columnRef.Location
		} else if dotStarNode, ok := expr.(*zetasqlast.DotStarNode); ok {
			// Handle qualified star like schema.table.* or table.*
			columnRef := convertDotStar(dotStarNode)
			target.Val = columnRef
			// Copy location from ColumnRef to ResTarget
			if cr, ok := columnRef.(*ast.ColumnRef); ok {
				target.Location = cr.Location
			}
		} else {
			target.Val = convertExpression(expr)
		}
	}

	// Convert the alias if present
	if alias := node.Alias(); alias != nil {
		if identifier := alias.Identifier(); identifier != nil {
			name := identifier.Name()
			target.Name = &name
		}
	}

	return target
}

// convertFromClause converts FROM clause
func convertFromClause(node *zetasqlast.FromClauseNode) *ast.List {
	if node == nil {
		return &ast.List{}
	}

	list := &ast.List{}
	if tableExpr := node.TableExpression(); tableExpr != nil {
		list.Items = append(list.Items, convertNode(tableExpr))
	}
	return list
}

// convertJoinNode converts a JOIN node
func convertJoinNode(node *zetasqlast.JoinNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	joinExpr := &ast.JoinExpr{
		Jointype: ast.JoinTypeInner, // Default to INNER
	}

	// Map ZetaSQL join type to sqlc join type
	switch node.JoinType() {
	case zetasqlast.DefaultJoinType, zetasqlast.InnerJoinType:
		joinExpr.Jointype = ast.JoinTypeInner
	case zetasqlast.LeftJoinType:
		joinExpr.Jointype = ast.JoinTypeLeft
	case zetasqlast.RightJoinType:
		joinExpr.Jointype = ast.JoinTypeRight
	case zetasqlast.FullJoinType:
		joinExpr.Jointype = ast.JoinTypeFull
	}

	// Convert left-hand side (first table)
	if lhs := node.Lhs(); lhs != nil {
		joinExpr.Larg = convertNode(lhs)
	}

	// Convert right-hand side (second table)
	if rhs := node.Rhs(); rhs != nil {
		joinExpr.Rarg = convertNode(rhs)
	}

	// Convert ON clause
	if onClause := node.OnClause(); onClause != nil {
		if expr := onClause.Expression(); expr != nil {
			joinExpr.Quals = convertExpression(expr)
		}
	}

	// Convert USING clause (if present)
	if usingClause := node.UsingClause(); usingClause != nil {
		list := &ast.List{}
		for _, key := range usingClause.Keys() {
			if key != nil {
				list.Items = append(list.Items, convertNode(key))
			}
		}
		joinExpr.UsingClause = list
	}

	return joinExpr
}

// convertWhereClause converts WHERE clause
func convertWhereClause(node *zetasqlast.WhereClauseNode) ast.Node {
	if node == nil {
		return nil
	}

	if expr := node.Expression(); expr != nil {
		return convertExpression(expr)
	}
	return nil
}

// convertGroupBy converts GROUP BY clause
func convertGroupBy(node *zetasqlast.GroupByNode) *ast.List {
	if node == nil {
		return nil
	}

	list := &ast.List{}
	for _, item := range node.GroupingItems() {
		if item != nil {
			list.Items = append(list.Items, convertNode(item))
		}
	}
	return list
}

// convertHaving converts HAVING clause
func convertHaving(node *zetasqlast.HavingNode) ast.Node {
	if node == nil {
		return nil
	}

	if expr := node.Expression(); expr != nil {
		return convertExpression(expr)
	}
	return nil
}

// convertOrderBy converts ORDER BY clause
func convertOrderBy(node *zetasqlast.OrderByNode) *ast.List {
	if node == nil {
		return nil
	}

	list := &ast.List{}
	for _, item := range node.OrderingExpressions() {
		if item != nil {
			sortBy := &ast.SortBy{}

			// Convert the expression being sorted
			if expr := item.Expression(); expr != nil {
				sortBy.Node = convertExpression(expr)
			}

			// TODO: Handle ASC/DESC and NULLS FIRST/LAST if needed
			// For now, just store the expression

			list.Items = append(list.Items, sortBy)
		}
	}
	return list
}

// convertTablePathExpression converts table path (e.g., project.dataset.table)
func convertTablePathExpression(node *zetasqlast.TablePathExpressionNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	if pathExpr := node.PathExpr(); pathExpr != nil {
		rangeVar, ok := convertPathExpression(pathExpr).(*ast.RangeVar)
		if !ok {
			return &ast.TODO{}
		}

		// Handle alias if present
		if aliasNode := node.Alias(); aliasNode != nil {
			if identifier := aliasNode.Identifier(); identifier != nil {
				aliasName := identifier.Name()
				rangeVar.Alias = &ast.Alias{
					Aliasname: &aliasName,
				}
			}
		}

		return rangeVar
	}

	return &ast.TODO{}
}

// convertPathExpression converts a path expression to a table/column reference
func convertPathExpression(node *zetasqlast.PathExpressionNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	// Extract path parts
	var parts []string
	for _, name := range node.Names() {
		if name != nil {
			parts = append(parts, name.Name())
		}
	}

	// Convert to RangeVar (table reference)
	if len(parts) == 0 {
		return &ast.TODO{}
	}

	rangeVar := &ast.RangeVar{
		Relname: &parts[len(parts)-1],
	}

	// Handle schema.table or project.dataset.table
	if len(parts) == 2 {
		rangeVar.Schemaname = &parts[0]
	} else if len(parts) == 3 {
		rangeVar.Catalogname = &parts[0]
		rangeVar.Schemaname = &parts[1]
	}

	return rangeVar
}

// convertIdentifier converts an identifier
func convertIdentifier(node *zetasqlast.IdentifierNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	str := node.Name()
	return &ast.String{Str: str}
}

// convertExpression converts any expression node
func convertExpression(node zetasqlast.ExpressionNode) ast.Node {
	if node == nil {
		return nil
	}

	switch expr := node.(type) {
	case *zetasqlast.PathExpressionNode:
		return convertColumnRef(expr)
	case *zetasqlast.IntLiteralNode:
		return convertIntLiteral(expr)
	case *zetasqlast.StringLiteralNode:
		return convertStringLiteral(expr)
	case *zetasqlast.BooleanLiteralNode:
		return convertBooleanLiteral(expr)
	case *zetasqlast.BinaryExpressionNode:
		return convertBinaryExpression(expr)
	case *zetasqlast.FunctionCallNode:
		return convertFunctionCall(expr)
	case *zetasqlast.StarNode:
		return &ast.ColumnRef{Name: "*"}
	case *zetasqlast.ParameterExprNode:
		return convertParameterExpr(expr)
	case *zetasqlast.AndExprNode:
		return convertAndExpr(expr)
	case *zetasqlast.OrExprNode:
		return convertOrExpr(expr)
	default:
		return &ast.TODO{}
	}
}

// convertColumnRef converts a path expression to a column reference
func convertColumnRef(node *zetasqlast.PathExpressionNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	// Extract path parts
	var parts []string
	for _, name := range node.Names() {
		if name != nil {
			parts = append(parts, name.Name())
		}
	}

	if len(parts) == 0 {
		return &ast.TODO{}
	}

	// Create ColumnRef with proper Fields structure
	fields := &ast.List{Items: []ast.Node{}}

	// Add all path parts as String nodes
	for _, part := range parts {
		fields.Items = append(fields.Items, &ast.String{Str: part})
	}

	return &ast.ColumnRef{
		Fields: fields,
		Name:   parts[len(parts)-1], // Keep name for backward compatibility
	}
}

// convertIntLiteral converts integer literal
func convertIntLiteral(node *zetasqlast.IntLiteralNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	return &ast.A_Const{
		Val: &ast.Integer{
			Ival: 0, // TODO: Parse node.Image() to get actual value
		},
	}
}

// convertStringLiteral converts string literal
func convertStringLiteral(node *zetasqlast.StringLiteralNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	return &ast.A_Const{
		Val: &ast.String{
			Str: node.Value(),
		},
	}
}

// convertBooleanLiteral converts boolean literal
func convertBooleanLiteral(node *zetasqlast.BooleanLiteralNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	return &ast.A_Const{
		Val: &ast.Boolean{
			Boolval: node.Value(),
		},
	}
}

// convertParameterExpr converts parameter expressions (? or @name)
func convertParameterExpr(node *zetasqlast.ParameterExprNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	// BigQuery supports both positional (?) and named (@name) parameters
	// For positional parameters, Position() returns the index (1-based)
	// For named parameters, Name() returns the identifier

	paramRef := &ast.ParamRef{}

	if nameNode := node.Name(); nameNode != nil {
		// Named parameter like @user_id
		// Store as a negative number to distinguish from positional
		// The actual name will be in the Dollar field
		paramRef.Number = -1
		paramRef.Dollar = false
		// Use negative location to distinguish from positional params
		paramRef.Location = -1
	} else {
		// Positional parameter like ?
		// Use Position() which is 1-based
		pos := node.Position()
		paramRef.Number = pos
		paramRef.Dollar = false
		// Use the parameter number as location to make each param unique
		// This is needed for sqlc's deduplication logic in find_params.go
		paramRef.Location = pos
	}

	return paramRef
}

// convertAndExpr converts AND expressions (logical conjunction)
func convertAndExpr(node *zetasqlast.AndExprNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	// AndExpr has multiple conjuncts (operands)
	conjuncts := node.Conjuncts()
	if len(conjuncts) == 0 {
		return &ast.TODO{}
	}

	// If only one conjunct, return it directly
	if len(conjuncts) == 1 {
		return convertExpression(conjuncts[0])
	}

	// Build a tree of BoolExpr nodes for multiple conjuncts
	// For "a AND b AND c", we need BoolExpr(AND, [a, b, c])
	boolExpr := &ast.BoolExpr{
		Boolop: ast.BoolExprTypeAnd,
		Args:   &ast.List{Items: []ast.Node{}},
	}

	for _, conjunct := range conjuncts {
		if conjunct != nil {
			converted := convertExpression(conjunct)
			boolExpr.Args.Items = append(boolExpr.Args.Items, converted)
		}
	}

	return boolExpr
}

// convertOrExpr converts OR expressions (logical disjunction)
func convertOrExpr(node *zetasqlast.OrExprNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	// OrExpr has multiple disjuncts (operands)
	disjuncts := node.Disjuncts()
	if len(disjuncts) == 0 {
		return &ast.TODO{}
	}

	// If only one disjunct, return it directly
	if len(disjuncts) == 1 {
		return convertExpression(disjuncts[0])
	}

	// Build a tree of BoolExpr nodes for multiple disjuncts
	// For "a OR b OR c", we need BoolExpr(OR, [a, b, c])
	boolExpr := &ast.BoolExpr{
		Boolop: ast.BoolExprTypeOr,
		Args:   &ast.List{Items: []ast.Node{}},
	}

	for _, disjunct := range disjuncts {
		if disjunct != nil {
			converted := convertExpression(disjunct)
			boolExpr.Args.Items = append(boolExpr.Args.Items, converted)
		}
	}

	return boolExpr
}

// convertBinaryExpression converts binary expressions (e.g., a + b, a = b)
func convertBinaryExpression(node *zetasqlast.BinaryExpressionNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	expr := &ast.A_Expr{
		Kind: 0, // Default operator expression
	}

	// Convert left operand
	if lhs := node.Lhs(); lhs != nil {
		expr.Lexpr = convertExpression(lhs)
	}

	// Convert right operand
	if rhs := node.Rhs(); rhs != nil {
		expr.Rexpr = convertExpression(rhs)
	}

	// Convert operator
	op := node.Op()
	expr.Name = &ast.List{
		Items: []ast.Node{&ast.String{Str: opToString(op)}},
	}

	return expr
}

// convertFunctionCall converts function calls
func convertFunctionCall(node *zetasqlast.FunctionCallNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	funcCall := &ast.FuncCall{
		Func:     &ast.FuncName{},
		Args:     &ast.List{},
		AggStar:  false, // Will be set based on arguments
		AggOrder: &ast.List{},
	}

	// Convert function name
	if funcNode := node.Function(); funcNode != nil {
		var parts []string
		for _, name := range funcNode.Names() {
			if name != nil {
				parts = append(parts, name.Name())
			}
		}
		if len(parts) > 0 {
			funcCall.Func.Name = parts[len(parts)-1]
		}
	}

	// Convert arguments
	for _, arg := range node.Arguments() {
		if arg != nil {
			funcCall.Args.Items = append(funcCall.Args.Items, convertExpression(arg))
		}
	}

	// Set AggStar for COUNT(*) style calls (no arguments)
	if len(node.Arguments()) == 0 {
		funcCall.AggStar = true
	}

	return funcCall
}

// opToString converts ZetaSQL binary operator to string
func opToString(op zetasqlast.BinaryOp) string {
	switch op {
	case zetasqlast.NotSetOp:
		return "="
	default:
		return fmt.Sprintf("op_%d", op)
	}
}

// TODO: Add conversion functions for:
// - Handling STRUCT field definitions
// - Handling ARRAY element types
// - Handling parameterized types (STRING(N), NUMERIC(P, S), etc.)
// - INSERT/UPDATE/DELETE statement conversion
