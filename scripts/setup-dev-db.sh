#!/bin/bash

# Setup Development Database Script
# This script sets up a local PostgreSQL database for development

set -e

echo "🚀 Setting up development database..."

# Database configuration
DB_NAME="ecommerce_eventsourcing"
DB_USER="postgres"
DB_PASSWORD="postgres"
DB_PORT="5432"

# Check if PostgreSQL is running
if ! pg_isready -p $DB_PORT > /dev/null 2>&1; then
    echo "❌ PostgreSQL is not running on port $DB_PORT"
    echo "Please start PostgreSQL and try again"
    exit 1
fi

echo "✅ PostgreSQL is running"

# Create database if it doesn't exist
if ! psql -U $DB_USER -lqt | cut -d \| -f 1 | grep -qw $DB_NAME; then
    echo "📊 Creating database: $DB_NAME"
    createdb -U $DB_USER $DB_NAME
    echo "✅ Database created: $DB_NAME"
else
    echo "✅ Database already exists: $DB_NAME"
fi

# Run migrations
echo "🔄 Running database migrations..."
ENVIRONMENT=development DB_NAME=$DB_NAME DB_USER=$DB_USER DB_PASSWORD=$DB_PASSWORD go run cmd/migrate/main.go -action=up

echo "🎉 Development database setup complete!"
echo ""
echo "📋 Database Information:"
echo "   Name: $DB_NAME"
echo "   User: $DB_USER"
echo "   Port: $DB_PORT"
echo "   Connection: postgres://$DB_USER:$DB_PASSWORD@localhost:$DB_PORT/$DB_NAME"
echo ""
echo "🚀 You can now run the application in production mode:"
echo "   ENVIRONMENT=production go run cmd/api/main.go"
