package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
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
	users       []db.Sqlce2etestUsers
	products    []db.Sqlce2etestProducts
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
			products, err := m.queries.ListProducts(ctx, sql.NullString{String: "Electronics", Valid: true})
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
			orders, err := m.queries.ListUserOrders(ctx, sql.NullInt64{Int64: 1, Valid: true})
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
		err := m.queries.CreateUser(ctx)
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
		err := m.queries.CreateProduct(ctx)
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
		err := m.queries.CreateOrder(ctx)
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
			user.ID.Int64,
			user.Username.String,
			user.Email.String,
			user.IsActive.Bool,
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
			product.ID.Int64,
			product.Name.String,
			product.Price.String,
			product.StockQuantity.Int64,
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
			order.ID.Int64,
			order.ProductName.String,
			order.Quantity.Int64,
			order.TotalPrice.String,
			order.Status.String,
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
func convertToFullUsers(users []db.ListUsersRow) []db.Sqlce2etestUsers {
	result := make([]db.Sqlce2etestUsers, len(users))
	for i, u := range users {
		result[i] = db.Sqlce2etestUsers{
			ID:       u.ID,
			Username: u.Username,
			Email:    u.Email,
			IsActive: sql.NullBool{Bool: true, Valid: true},
		}
	}
	return result
}

func convertToFullProducts(products []db.ListProductsRow) []db.Sqlce2etestProducts {
	result := make([]db.Sqlce2etestProducts, len(products))
	for i, p := range products {
		result[i] = db.Sqlce2etestProducts{
			ID:            p.ID,
			Name:          p.Name,
			Price:         p.Price,
			StockQuantity: p.StockQuantity,
			IsActive:      sql.NullBool{Bool: true, Valid: true},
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
	flag.Parse()

	// Check for credentials
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		fmt.Println("Error: GOOGLE_APPLICATION_CREDENTIALS environment variable not set")
		fmt.Println("Please set it to point to your test_credentials.json file")
		os.Exit(1)
	}

	// CLI mode - run a single query and exit
	if *users || *products || *orders {
		runCLI(*users, *products, *orders)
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
				u.ID.Int64, u.Username.String, u.Email.String)
		}
	}

	if products {
		fmt.Println("=== List Products ===")
		result, err := queries.ListProducts(ctx, sql.NullString{String: "Electronics", Valid: true})
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SUCCESS: Found %d products\n", len(result))
		for _, p := range result {
			fmt.Printf("  - ID: %d, Name: %s, Price: %s, Stock: %d\n",
				p.ID.Int64, p.Name.String, p.Price.String, p.StockQuantity.Int64)
		}
	}

	if orders {
		fmt.Println("=== List Orders ===")
		result, err := queries.ListUserOrders(ctx, sql.NullInt64{Int64: 1, Valid: true})
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SUCCESS: Found %d orders\n", len(result))
		for _, o := range result {
			fmt.Printf("  - ID: %d, Product: %s, Quantity: %d, Total: %s\n",
				o.ID.Int64, o.ProductName.String, o.Quantity.Int64, o.TotalPrice.String)
		}
	}
}
