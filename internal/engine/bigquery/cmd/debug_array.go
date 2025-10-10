package main

import (
	"fmt"
	"log"

	"github.com/goccy/go-zetasql"
	"github.com/goccy/go-zetasql/ast"
)

func main() {
	sql := `CREATE TABLE test.products (
		id INT64,
		tags ARRAY<STRING>
	)`

	fmt.Println("Parsing SQL...")
	zetaNode, err := zetasql.ParseStatement(sql, zetasql.NewParserOptions())
	if err != nil {
		log.Fatalf("Parse error: %v", err)
	}

	fmt.Printf("\nParsed node type: %T\n", zetaNode)

	// Cast to CreateTableStatementNode
	createTable, ok := zetaNode.(*ast.CreateTableStatementNode)
	if !ok {
		log.Fatalf("Not a CREATE TABLE statement")
	}

	fmt.Println("\n===  Using DebugString ===")
	debugStr := createTable.DebugString(10)
	fmt.Println(debugStr)

	// Get column list
	tableElemList := createTable.TableElementList()
	if tableElemList == nil {
		log.Fatalf("No table element list")
	}

	columns := tableElemList.Elements()
	fmt.Printf("\nNumber of columns: %d\n", len(columns))

	for i, col := range columns {
		colDef, ok := col.(*ast.ColumnDefinitionNode)
		if !ok {
			continue
		}

		colName := colDef.Name()
		fmt.Printf("\n=== Column %d: %s ===\n", i, colName.Name())

		colSchema := colDef.Schema()
		if colSchema == nil {
			fmt.Println("  Schema is nil")
			continue
		}

		fmt.Printf("  Schema NumChildren: %d\n", colSchema.NumChildren())
		for j := 0; j < colSchema.NumChildren(); j++ {
			child := colSchema.Child(j)
			fmt.Printf("    Child %d type: %T\n", j, child)
		}

		typeParams := colSchema.TypeParameters()
		if typeParams != nil {
			fmt.Printf("  TypeParameters NumChildren: %d\n", typeParams.NumChildren())
			for j := 0; j < typeParams.NumChildren(); j++ {
				param := typeParams.Child(j)
				fmt.Printf("    TypeParam %d type: %T\n", j, param)
			}
		} else {
			fmt.Println("  TypeParameters: nil")
		}
	}
}
