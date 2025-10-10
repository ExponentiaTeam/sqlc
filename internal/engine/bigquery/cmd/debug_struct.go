package main

import (
	"fmt"
	"log"

	"github.com/goccy/go-zetasql"
	"github.com/goccy/go-zetasql/ast"
)

func main() {
	// Test STRUCT column definition
	sql := `
	CREATE TABLE test_table (
		id INT64,
		simple_struct STRUCT<name STRING, age INT64>,
		nested_struct STRUCT<user STRUCT<name STRING, email STRING>, created_at TIMESTAMP>,
		array_of_struct ARRAY<STRUCT<tag STRING, value INT64>>
	);
	`

	stmt, err := zetasql.ParseStatement(sql, zetasql.NewParserOptions())
	if err != nil {
		log.Fatalf("Failed to parse: %v", err)
	}

	createStmt, ok := stmt.(*ast.CreateTableStatementNode)
	if !ok {
		log.Fatal("Not a CREATE TABLE statement")
	}

	tableElemList := createStmt.TableElementList()
	if tableElemList == nil {
		log.Fatal("No table element list")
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

		fmt.Printf("  Schema type: %T\n", colSchema)
		fmt.Printf("  Schema NumChildren: %d\n", colSchema.NumChildren())

		// Print all children
		for j := 0; j < colSchema.NumChildren(); j++ {
			child := colSchema.Child(j)
			fmt.Printf("    Child %d type: %T\n", j, child)

			// If it's a StructColumnSchemaNode, explore it
			if structSchema, ok := child.(*ast.StructColumnSchemaNode); ok {
				fmt.Printf("      StructColumnSchema NumChildren: %d\n", structSchema.NumChildren())

				if fields := structSchema.StructFields(); fields != nil {
					fmt.Printf("        Fields: %d\n", len(fields))
					for k, field := range fields {
						fmt.Printf("          Field %d type: %T\n", k, field)

						if name := field.Name(); name != nil {
							fmt.Printf("            Field name: %s\n", name.Name())
						}
						if schema := field.Schema(); schema != nil {
							fmt.Printf("            Field schema type: %T\n", schema)
							fmt.Printf("            Field schema NumChildren: %d\n", schema.NumChildren())
							if schema.NumChildren() > 0 {
								firstChild := schema.Child(0)
								fmt.Printf("              Field schema child 0: %T\n", firstChild)
							}
						}
					}
				}
			}

			// If it's an ArrayColumnSchemaNode, check if element is STRUCT
			if arraySchema, ok := child.(*ast.ArrayColumnSchemaNode); ok {
				fmt.Printf("      ArrayColumnSchema detected\n")
				if elemSchema := arraySchema.ElementSchema(); elemSchema != nil {
					fmt.Printf("        Element schema type: %T\n", elemSchema)
					fmt.Printf("        Element schema NumChildren: %d\n", elemSchema.NumChildren())

					// Check if element is a STRUCT
					if elemSchema.NumChildren() > 0 {
						elemChild := elemSchema.Child(0)
						fmt.Printf("          Element child 0 type: %T\n", elemChild)

						if structSchema, ok := elemChild.(*ast.StructColumnSchemaNode); ok {
							fmt.Printf("            Found STRUCT inside ARRAY!\n")
							if fields := structSchema.StructFields(); fields != nil {
								fmt.Printf("            Struct has %d fields\n", len(fields))
								for k, field := range fields {
									if name := field.Name(); name != nil {
										fmt.Printf("              Field %d: %s\n", k, name.Name())
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
