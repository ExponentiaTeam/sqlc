# Quick Start Guide

Get up and running in 3 minutes! 🚀

## Step 1: Set Credentials

```bash
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/test_credentials.json
```

For this demo:
```bash
export GOOGLE_APPLICATION_CREDENTIALS=../../test_credentials.json
```

## Step 2: Load Sample Data

```bash
cd examples/bq-playground
bq query --project_id=gifted-airway-459807-s9 --use_legacy_sql=false < seed_data.sql
```

## Step 3: Run!

```bash
./run.sh
```

Or manually:
```bash
go mod download
go run cmd/main.go
```

## 🎮 Controls

- **↑/↓**: Navigate
- **Enter**: Select
- **Tab**: Switch fields (in create forms)
- **q**: Back/Quit

## 📋 What to Try

1. **List Users** - See the 3 sample users (alice, bob, charlie)
2. **List Products** - Browse 5 sample products
3. **List Orders** - View orders with JOIN showing product names!
4. **Create New Records** - Try creating users/products/orders

## 🐛 Troubleshooting

**"Credentials not set"**
→ Run: `export GOOGLE_APPLICATION_CREDENTIALS=/path/to/test_credentials.json`

**"No data showing"**
→ Load seed data: `bq query --project_id=gifted-airway-459807-s9 < seed_data.sql`

**"Permission denied"**
→ Check your service account has BigQuery permissions

## 💡 Pro Tips

- The app demonstrates **live BigQuery queries** - every list refresh hits the database
- Check out `db/queries.sql.go` to see the generated code
- The JOIN query in "List Orders" shows **table alias resolution working perfectly**
- All CRUD operations use **type-safe, generated Go code**

Enjoy the playground! 🎉
