#!/bin/bash

# Database setup script for go-auth system
echo "Setting up database for go-auth system..."

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Default values if not set in .env
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5433}
DB_NAME=${DB_NAME:-go_auth_db}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-securepassword123}

echo "Connecting to database: $DB_HOST:$DB_PORT/$DB_NAME as $DB_USER"

# Check if PostgreSQL is running
if ! nc -z $DB_HOST $DB_PORT; then
    echo "Error: PostgreSQL is not running on $DB_HOST:$DB_PORT"
    echo "Please start PostgreSQL first:"
    echo "  docker compose up -d postgres"
    exit 1
fi

# Create database if it doesn't exist
PGPASSWORD=$DB_PASSWORD createdb -h $DB_HOST -p $DB_PORT -U $DB_USER $DB_NAME 2>/dev/null || echo "Database $DB_NAME already exists"

# Run the initialization script
echo "Creating tables..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f init_db.sql

if [ $? -eq 0 ]; then
    echo "Database setup completed successfully!"
    echo "You can now run the Go application:"
    echo "  go run main.go"
else
    echo "Database setup failed. Please check the error messages above."
    exit 1
fi
