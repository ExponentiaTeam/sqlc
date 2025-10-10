package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sqlc-dev/sqlc/examples/bq-playground/db"

	_ "github.com/viant/bigquery" // BigQuery driver
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginTop(1).
			MarginBottom(1)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true)

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86"))
)

type view int

const (
	menuView view = iota
	usersView
	productsView
	ordersView
	createUserView
	createProductView
	createOrderView
)

type model struct {
	queries     *db.Queries
	sqlDB       *sql.DB // Keep reference for direct queries
	currentView view
	cursor      int
	users       []db.Sqlce2etestUser
	products    []db.Sqlce2etestProduct
	orders      []db.ListUserOrdersRow
	message     string
	isError     bool
	input       string
	inputFields []string
	inputIndex  int
}

func initialModel() model {
	// Set up BigQuery connection using the viant/bigquery driver
	projectID := "gifted-airway-459807-s9"
	datasetID := "sqlce2etest"

	// Connection string format: bigquery://projectID/[location/]datasetID
	// The driver will use GOOGLE_APPLICATION_CREDENTIALS env var for auth
	dsn := fmt.Sprintf("bigquery://%s/%s", projectID, datasetID)

	sqlDB, err := sql.Open("bigquery", dsn)
	if err != nil {
		fmt.Printf("Failed to open BigQuery connection: %v\n", err)
		os.Exit(1)
	}

	queries := db.New(sqlDB)

	return model{
		queries:     queries,
		sqlDB:       sqlDB, // Save for direct queries
		currentView: menuView,
		cursor:      0,
		inputFields: make([]string, 5),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.currentView == menuView {
				return m, tea.Quit
			}
			// Go back to menu from any other view
			m.currentView = menuView
			m.cursor = 0
			m.message = ""
			m.input = ""
			m.inputIndex = 0
			m.inputFields = make([]string, 5)
			return m, nil

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			maxCursor := 0
			switch m.currentView {
			case menuView:
				maxCursor = 5
			case usersView:
				maxCursor = len(m.users) - 1
			case productsView:
				maxCursor = len(m.products) - 1
			case ordersView:
				maxCursor = len(m.orders) - 1
			}
			if m.cursor < maxCursor {
				m.cursor++
			}

		case "enter":
			return m.handleEnter()

		default:
			// Handle text input in create views
			if m.currentView >= createUserView {
				if msg.String() == "tab" {
					m.inputIndex++
					maxFields := 0
					switch m.currentView {
					case createUserView:
						maxFields = 3
					case createProductView:
						maxFields = 5
					case createOrderView:
						maxFields = 5
					}
					if m.inputIndex > maxFields {
						m.inputIndex = 0
					}
				} else if msg.String() == "backspace" {
					if len(m.inputFields[m.inputIndex]) > 0 {
						m.inputFields[m.inputIndex] = m.inputFields[m.inputIndex][:len(m.inputFields[m.inputIndex])-1]
					}
				} else if len(msg.String()) == 1 {
					m.inputFields[m.inputIndex] += msg.String()
				}
			}
		}
	}

	return m, nil
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	ctx := context.Background()

	switch m.currentView {
	case menuView:
		switch m.cursor {
		case 0: // List Users
			users, err := m.queries.ListUsers(ctx, db.ListUsersParams{Limit: 100, Offset: 0})
			if err != nil {
				m.message = fmt.Sprintf("Error: %v", err)
				m.isError = true
				return m, nil
			}
			m.users = convertToFullUsers(users)
			m.currentView = usersView
			m.cursor = 0
			m.message = ""

		case 1: // List Products
			products, err := m.queries.ListProducts(ctx, "Electronics")
			if err != nil {
				m.message = fmt.Sprintf("Error: %v", err)
				m.isError = true
				return m, nil
			}
			m.products = convertToFullProducts(products)
			m.currentView = productsView
			m.cursor = 0
			m.message = ""

		case 2: // List Orders
			// Show orders for user ID 1
			orders, err := m.queries.ListUserOrders(ctx, 1)
			if err != nil {
				m.message = fmt.Sprintf("Error: %v", err)
				m.isError = true
				return m, nil
			}
			m.orders = orders
			m.currentView = ordersView
			m.cursor = 0
			m.message = ""

		case 3: // Create User
			m.currentView = createUserView
			m.cursor = 0
			m.inputIndex = 0
			m.inputFields = make([]string, 5)
			m.message = ""

		case 4: // Create Product
			m.currentView = createProductView
			m.cursor = 0
			m.inputIndex = 0
			m.inputFields = make([]string, 5)
			m.message = ""

		case 5: // Create Order
			m.currentView = createOrderView
			m.cursor = 0
			m.inputIndex = 0
			m.inputFields = make([]string, 5)
			m.message = ""
		}

	case createUserView:
		// Create user with input fields
		id, _ := strconv.ParseInt(m.inputFields[0], 10, 64)
		err := m.queries.CreateUser(ctx, db.CreateUserParams{
			ID:       id,
			Username: m.inputFields[1],
			Email:    m.inputFields[2],
			IsActive: true,
		})
		if err != nil {
			m.message = fmt.Sprintf("Error creating user: %v", err)
			m.isError = true
		} else {
			m.message = fmt.Sprintf("User created successfully! ID: %d", id)
			m.isError = false
			m.currentView = menuView
			m.inputFields = make([]string, 5)
		}

	case createProductView:
		id, _ := strconv.ParseInt(m.inputFields[0], 10, 64)
		stock, _ := strconv.ParseInt(m.inputFields[4], 10, 64)
		err := m.queries.CreateProduct(ctx, db.CreateProductParams{
			ID:            id,
			Name:          m.inputFields[1],
			Description:   sql.NullString{String: m.inputFields[2], Valid: m.inputFields[2] != ""},
			Price:         m.inputFields[3],
			StockQuantity: stock,
			Category:      "General",
			IsActive:      true,
		})
		if err != nil {
			m.message = fmt.Sprintf("Error creating product: %v", err)
			m.isError = true
		} else {
			m.message = fmt.Sprintf("Product created successfully! ID: %d", id)
			m.isError = false
			m.currentView = menuView
			m.inputFields = make([]string, 5)
		}

	case createOrderView:
		id, _ := strconv.ParseInt(m.inputFields[0], 10, 64)
		userID, _ := strconv.ParseInt(m.inputFields[1], 10, 64)
		productID, _ := strconv.ParseInt(m.inputFields[2], 10, 64)
		quantity, _ := strconv.ParseInt(m.inputFields[3], 10, 64)
		err := m.queries.CreateOrder(ctx, db.CreateOrderParams{
			ID:         id,
			UserID:     userID,
			ProductID:  productID,
			Quantity:   quantity,
			TotalPrice: m.inputFields[4],
			Status:     "pending",
		})
		if err != nil {
			m.message = fmt.Sprintf("Error creating order: %v", err)
			m.isError = true
		} else {
			m.message = fmt.Sprintf("Order created successfully! ID: %d", id)
			m.isError = false
			m.currentView = menuView
			m.inputFields = make([]string, 5)
		}
	}

	return m, nil
}

func (m model) View() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render("🎮 BigQuery Playground - sqlc Demo"))
	s.WriteString("\n\n")

	if m.message != "" {
		if m.isError {
			s.WriteString(errorStyle.Render(m.message))
		} else {
			s.WriteString(successStyle.Render(m.message))
		}
		s.WriteString("\n\n")
	}

	switch m.currentView {
	case menuView:
		s.WriteString(renderMenu(m))
	case usersView:
		s.WriteString(renderUsers(m))
	case productsView:
		s.WriteString(renderProducts(m))
	case ordersView:
		s.WriteString(renderOrders(m))
	case createUserView:
		s.WriteString(renderCreateUser(m))
	case createProductView:
		s.WriteString(renderCreateProduct(m))
	case createOrderView:
		s.WriteString(renderCreateOrder(m))
	}

	s.WriteString("\n\n")
	s.WriteString(infoStyle.Render("↑/↓: navigate • enter: select • q: back/quit"))
	s.WriteString("\n")

	return s.String()
}

func renderMenu(m model) string {
	var s strings.Builder

	menu := []string{
		"📋 List Users",
		"📦 List Products",
		"🛒 List Orders",
		"➕ Create User",
		"➕ Create Product",
		"➕ Create Order",
	}

	for i, item := range menu {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
			s.WriteString(selectedStyle.Render(cursor + " " + item))
		} else {
			s.WriteString(normalStyle.Render(cursor + " " + item))
		}
		s.WriteString("\n")
	}

	return s.String()
}

func renderUsers(m model) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render(fmt.Sprintf("👥 Users (%d)", len(m.users))))
	s.WriteString("\n\n")

	if len(m.users) == 0 {
		s.WriteString(infoStyle.Render("No users found. Create one from the main menu!"))
		return s.String()
	}

	for i, user := range m.users {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		userStr := fmt.Sprintf("%s ID: %d | %s (%s) | Active: %v",
			cursor,
			user.ID,
			user.Username,
			user.Email,
			user.IsActive,
		)

		if m.cursor == i {
			s.WriteString(selectedStyle.Render(userStr))
		} else {
			s.WriteString(normalStyle.Render(userStr))
		}
		s.WriteString("\n")
	}

	return s.String()
}

func renderProducts(m model) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render(fmt.Sprintf("📦 Products (%d)", len(m.products))))
	s.WriteString("\n\n")

	if len(m.products) == 0 {
		s.WriteString(infoStyle.Render("No products found. Create one from the main menu!"))
		return s.String()
	}

	for i, product := range m.products {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		productStr := fmt.Sprintf("%s ID: %d | %s | $%s | Stock: %d",
			cursor,
			product.ID,
			product.Name,
			product.Price,
			product.StockQuantity,
		)

		if m.cursor == i {
			s.WriteString(selectedStyle.Render(productStr))
		} else {
			s.WriteString(normalStyle.Render(productStr))
		}
		s.WriteString("\n")
	}

	return s.String()
}

func renderOrders(m model) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render(fmt.Sprintf("🛒 Orders (%d)", len(m.orders))))
	s.WriteString("\n\n")

	if len(m.orders) == 0 {
		s.WriteString(infoStyle.Render("No orders found. Create one from the main menu!"))
		return s.String()
	}

	for i, order := range m.orders {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		orderStr := fmt.Sprintf("%s ID: %d | %s x%d | Total: $%s | %s",
			cursor,
			order.ID,
			order.ProductName,
			order.Quantity,
			order.TotalPrice,
			order.Status,
		)

		if m.cursor == i {
			s.WriteString(selectedStyle.Render(orderStr))
		} else {
			s.WriteString(normalStyle.Render(orderStr))
		}
		s.WriteString("\n")
	}

	return s.String()
}

func renderCreateUser(m model) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("➕ Create New User"))
	s.WriteString("\n\n")
	s.WriteString(infoStyle.Render("Use Tab to switch fields, Enter to submit"))
	s.WriteString("\n\n")

	fields := []string{"ID", "Username", "Email"}
	for i, field := range fields {
		prefix := "  "
		if i == m.inputIndex {
			prefix = "> "
		}
		s.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, field, m.inputFields[i]))
	}

	return s.String()
}

func renderCreateProduct(m model) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("➕ Create New Product"))
	s.WriteString("\n\n")
	s.WriteString(infoStyle.Render("Use Tab to switch fields, Enter to submit"))
	s.WriteString("\n\n")

	fields := []string{"ID", "Name", "Description", "Price", "Stock", "Category"}
	for i, field := range fields[:len(fields)-1] {
		prefix := "  "
		if i == m.inputIndex {
			prefix = "> "
		}
		s.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, field, m.inputFields[i]))
	}

	return s.String()
}

func renderCreateOrder(m model) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("➕ Create New Order"))
	s.WriteString("\n\n")
	s.WriteString(infoStyle.Render("Use Tab to switch fields, Enter to submit"))
	s.WriteString("\n\n")

	fields := []string{"ID", "User ID", "Product ID", "Quantity", "Total Price", "Status"}
	for i, field := range fields[:len(fields)-1] {
		prefix := "  "
		if i == m.inputIndex {
			prefix = "> "
		}
		s.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, field, m.inputFields[i]))
	}

	return s.String()
}

// Helper functions to convert list results to full structs
func convertToFullUsers(users []db.ListUsersRow) []db.Sqlce2etestUser {
	result := make([]db.Sqlce2etestUser, len(users))
	for i, u := range users {
		result[i] = db.Sqlce2etestUser{
			ID:       u.ID,
			Username: u.Username,
			Email:    u.Email,
			IsActive: true,
		}
	}
	return result
}

func convertToFullProducts(products []db.ListProductsRow) []db.Sqlce2etestProduct {
	result := make([]db.Sqlce2etestProduct, len(products))
	for i, p := range products {
		result[i] = db.Sqlce2etestProduct{
			ID:            p.ID,
			Name:          p.Name,
			Price:         p.Price,
			StockQuantity: p.StockQuantity,
			IsActive:      true,
		}
	}
	return result
}

// Note: We use the viant/bigquery driver which properly implements database/sql
// This allows sqlc-generated code to work directly with BigQuery

func main() {
	// CLI flags
	users := flag.Bool("users", false, "List users")
	products := flag.Bool("products", false, "List products")
	orders := flag.Bool("orders", false, "List orders")
	queryName := flag.String("query", "", "Run a specific query by name (e.g., GetUser, ListProducts)")
	queryArgs := flag.String("args", "", "JSON object with query arguments (e.g., '{\"id\": 1}')")
	flag.Parse()

	// Check for credentials
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		fmt.Println("Error: GOOGLE_APPLICATION_CREDENTIALS environment variable not set")
		fmt.Println("Please set it to point to your test_credentials.json file")
		os.Exit(1)
	}

	// CLI mode - run a single query and exit
	if *users || *products || *orders || *queryName != "" {
		if *queryName != "" {
			runGenericQuery(*queryName, *queryArgs)
		} else {
			runCLI(*users, *products, *orders)
		}
		return
	}

	// TUI mode - run the interactive terminal UI
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}

func runCLI(users, products, orders bool) {
	ctx := context.Background()
	projectID := "gifted-airway-459807-s9"
	datasetID := "sqlce2etest"
	dsn := fmt.Sprintf("bigquery://%s/%s", projectID, datasetID)

	sqlDB, err := sql.Open("bigquery", dsn)
	if err != nil {
		fmt.Printf("Failed to open BigQuery connection: %v\n", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	queries := db.New(sqlDB)

	if users {
		fmt.Println("=== List Users ===")
		result, err := queries.ListUsers(ctx, db.ListUsersParams{
			Limit:  10,
			Offset: 0,
		})
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SUCCESS: Found %d users\n", len(result))
		for _, u := range result {
			fmt.Printf("  - ID: %d, Username: %s, Email: %s\n",
				u.ID, u.Username, u.Email)
		}
	}

	if products {
		fmt.Println("=== List Products ===")
		result, err := queries.ListProducts(ctx, "Electronics")
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SUCCESS: Found %d products\n", len(result))
		for _, p := range result {
			fmt.Printf("  - ID: %d, Name: %s, Price: %s, Stock: %d\n",
				p.ID, p.Name, p.Price, p.StockQuantity)
		}
	}

	if orders {
		fmt.Println("=== List Orders ===")
		result, err := queries.ListUserOrders(ctx, 1)
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SUCCESS: Found %d orders\n", len(result))
		for _, o := range result {
			fmt.Printf("  - ID: %d, Product: %s, Quantity: %d, Total: %s\n",
				o.ID, o.ProductName, o.Quantity, o.TotalPrice)
		}
	}
}

// runGenericQuery runs any generated query by name using reflection
func runGenericQuery(queryName, argsJSON string) {
	ctx := context.Background()
	projectID := "gifted-airway-459807-s9"
	datasetID := "sqlce2etest"
	dsn := fmt.Sprintf("bigquery://%s/%s", projectID, datasetID)

	sqlDB, err := sql.Open("bigquery", dsn)
	if err != nil {
		fmt.Printf("Failed to open BigQuery connection: %v\n", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	queries := db.New(sqlDB)

	fmt.Printf("=== Running Query: %s ===\n", queryName)

	// Use reflection to find and call the method
	queriesValue := reflect.ValueOf(queries)
	method := queriesValue.MethodByName(queryName)

	if !method.IsValid() {
		fmt.Printf("ERROR: Query '%s' not found\n", queryName)
		fmt.Println("\nAvailable queries:")
		queriesType := reflect.TypeOf(queries)
		for i := 0; i < queriesType.NumMethod(); i++ {
			m := queriesType.Method(i)
			if m.Name != "WithTx" { // Skip internal methods
				fmt.Printf("  - %s\n", m.Name)
			}
		}
		os.Exit(1)
	}

	// Prepare arguments
	methodType := method.Type()
	numArgs := methodType.NumIn()

	args := []reflect.Value{reflect.ValueOf(ctx)}

	if numArgs > 1 {
		// Parse JSON args if provided
		if argsJSON == "" {
			fmt.Printf("ERROR: Query '%s' requires arguments\n", queryName)
			fmt.Printf("Expected %d argument(s) (after context)\n", numArgs-1)
			fmt.Println("\nExample usage:")
			fmt.Printf("  go run cmd/main.go --query=%s --args='{\"id\": 1}'\n", queryName)
			os.Exit(1)
		}

		// Parse the JSON into a map
		var argsMap map[string]interface{}
		if err := json.Unmarshal([]byte(argsJSON), &argsMap); err != nil {
			fmt.Printf("ERROR: Invalid JSON arguments: %v\n", err)
			os.Exit(1)
		}

		// Build the argument value based on the expected type
		argType := methodType.In(1)
		typeName := argType.String()

		// Check if it's a sql.Null* type or primitive (single parameter)
		// sql.Null* types: sql.NullString, sql.NullInt64, sql.NullBool, sql.NullTime, sql.NullFloat64
		isSingleParam := strings.HasPrefix(typeName, "sql.Null") ||
			argType.Kind() != reflect.Struct

		if isSingleParam {
			// Single parameter (sql.Null* or primitive) - use the first value from JSON
			if len(argsMap) != 1 {
				fmt.Printf("ERROR: Expected single parameter, got %d values\n", len(argsMap))
				os.Exit(1)
			}

			// Get the single value
			var val interface{}
			for _, v := range argsMap {
				val = v
				break
			}

			// Create the appropriate type
			argValue := reflect.New(argType).Elem()
			setFieldFromJSON(argValue, val)
			fmt.Printf("DEBUG: Created arg of type %s with value: %+v\n", argType.String(), argValue.Interface())
			args = append(args, argValue)
		} else {
			// Struct parameter (generated params struct) - populate fields from JSON map
			argValue := reflect.New(argType).Elem()

			for i := 0; i < argType.NumField(); i++ {
				field := argType.Field(i)
				jsonTag := field.Tag.Get("json")
				if jsonTag == "" {
					jsonTag = field.Name
				}

				if val, ok := argsMap[jsonTag]; ok {
					fieldValue := argValue.Field(i)
					setFieldFromJSON(fieldValue, val)
				}
			}

			args = append(args, argValue)
		}
	}

	// Call the method
	results := method.Call(args)

	// Check for error (last return value is always error)
	if len(results) > 0 {
		lastResult := results[len(results)-1]
		if !lastResult.IsNil() {
			err := lastResult.Interface().(error)
			fmt.Printf("ERROR: %v\n", err)
			os.Exit(1)
		}
	}

	// Print the result (if not just an error)
	if len(results) > 1 {
		result := results[0].Interface()
		resultJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Printf("ERROR marshaling result: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SUCCESS:\n%s\n", string(resultJSON))
	} else {
		fmt.Println("SUCCESS: Query executed (no return value)")
	}
}

// Helper function to set struct field values from JSON
func setFieldFromJSON(field reflect.Value, val interface{}) {
	switch field.Type().String() {
	case "sql.NullInt64":
		if v, ok := val.(float64); ok {
			field.Set(reflect.ValueOf(sql.NullInt64{Int64: int64(v), Valid: true}))
		}
	case "sql.NullString":
		if v, ok := val.(string); ok {
			field.Set(reflect.ValueOf(sql.NullString{String: v, Valid: true}))
		}
	case "sql.NullBool":
		if v, ok := val.(bool); ok {
			field.Set(reflect.ValueOf(sql.NullBool{Bool: v, Valid: true}))
		}
	case "int64":
		if v, ok := val.(float64); ok {
			field.SetInt(int64(v))
		}
	case "string":
		if v, ok := val.(string); ok {
			field.SetString(v)
		}
	case "bool":
		if v, ok := val.(bool); ok {
			field.SetBool(v)
		}
	}
}
