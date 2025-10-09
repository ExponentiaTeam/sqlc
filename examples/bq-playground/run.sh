#!/bin/bash

# BigQuery Playground Runner
# This script sets up and runs the playground application

set -e

PROJECT_ID="gifted-airway-459807-s9"
DATASET="sqlce2etest"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}🎮 BigQuery Playground Setup${NC}"
echo ""

# Check for credentials
if [ -z "$GOOGLE_APPLICATION_CREDENTIALS" ]; then
    echo -e "${RED}Error: GOOGLE_APPLICATION_CREDENTIALS not set${NC}"
    echo "Please set it to your test_credentials.json path:"
    echo "  export GOOGLE_APPLICATION_CREDENTIALS=/path/to/test_credentials.json"
    exit 1
fi

if [ ! -f "$GOOGLE_APPLICATION_CREDENTIALS" ]; then
    echo -e "${RED}Error: Credentials file not found: $GOOGLE_APPLICATION_CREDENTIALS${NC}"
    exit 1
fi

echo -e "${GREEN}✓${NC} Credentials found"

# Check if bq CLI is available
if command -v bq &> /dev/null; then
    echo -e "${GREEN}✓${NC} bq CLI available"

    # Ask if user wants to load seed data
    read -p "Load seed data into BigQuery? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${BLUE}Loading seed data...${NC}"
        bq query --project_id=$PROJECT_ID --use_legacy_sql=false < seed_data.sql
        echo -e "${GREEN}✓${NC} Seed data loaded"
    fi
else
    echo -e "${BLUE}ℹ${NC}  bq CLI not found (optional)"
    echo "   Install: https://cloud.google.com/sdk/docs/install"
fi

echo ""
echo -e "${BLUE}Installing dependencies...${NC}"
go mod download

echo ""
echo -e "${GREEN}✓${NC} Setup complete!"
echo ""
echo -e "${BLUE}Starting playground...${NC}"
echo ""

# Run the application
go run cmd/main.go
