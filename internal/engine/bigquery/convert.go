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
	for i := 0; i < node.ColumnsLength(); i++ {
		col := node.Column(i)
		if col != nil {
			list.Items = append(list.Items, convertSelectColumn(col))
		}
	}
	return list
}

// convertSelectColumn converts a SELECT column
func convertSelectColumn(node *zetasqlast.SelectColumnNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	target := &ast.ResTarget{}

	// Convert the expression
	if expr := node.Expression(); expr != nil {
		target.Val = convertExpression(expr)
	}

	// Convert the alias if present
	if alias := node.Alias(); alias != nil {
		if identifier := alias.Identifier(); identifier != nil {
			name := identifier.IdString()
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
	for i := 0; i < node.GroupingItemsLength(); i++ {
		item := node.GroupingItem(i)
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

// convertTablePathExpression converts table path (e.g., project.dataset.table)
func convertTablePathExpression(node *zetasqlast.TablePathExpressionNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	if pathExpr := node.PathExpr(); pathExpr != nil {
		return convertPathExpression(pathExpr)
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
	for i := 0; i < node.NamesLength(); i++ {
		name := node.Name(i)
		if name != nil {
			parts = append(parts, name.IdString())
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

	str := node.IdString()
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
	for i := 0; i < node.NamesLength(); i++ {
		name := node.Name(i)
		if name != nil {
			parts = append(parts, name.IdString())
		}
	}

	if len(parts) == 0 {
		return &ast.TODO{}
	}

	// Simple column reference
	if len(parts) == 1 {
		return &ast.ColumnRef{Name: parts[0]}
	}

	// table.column reference
	return &ast.ColumnRef{Name: parts[len(parts)-1]}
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
			Str: node.StringValue(),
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
			Bool: node.Value(),
		},
	}
}

// convertBinaryExpression converts binary expressions (e.g., a + b, a = b)
func convertBinaryExpression(node *zetasqlast.BinaryExpressionNode) ast.Node {
	if node == nil {
		return &ast.TODO{}
	}

	expr := &ast.A_Expr{
		Kind: ast.AEXPR_OP,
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
		AggStar:  node.IsStar(),
		AggOrder: &ast.List{},
	}

	// Convert function name
	if funcNode := node.Function(); funcNode != nil {
		if pathExpr, ok := funcNode.(*zetasqlast.PathExpressionNode); ok {
			var parts []string
			for i := 0; i < pathExpr.NamesLength(); i++ {
				name := pathExpr.Name(i)
				if name != nil {
					parts = append(parts, name.IdString())
				}
			}
			if len(parts) > 0 {
				funcCall.Func.Name = parts[len(parts)-1]
			}
		}
	}

	// Convert arguments
	for i := 0; i < node.ArgumentsLength(); i++ {
		arg := node.Argument(i)
		if arg != nil {
			funcCall.Args.Items = append(funcCall.Args.Items, convertExpression(arg))
		}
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
