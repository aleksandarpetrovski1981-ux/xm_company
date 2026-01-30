#!/bin/bash
set -e

echo "🚀 Setting up Company Service..."

# Clean previous setup
echo "📦 Cleaning previous setup..."
docker-compose down -v 2>/dev/null || true

# Setup environment
echo "⚙️  Setting up configuration..."
if [ ! -f config.env ]; then
    cp config.env.example config.env
    echo "✅ Created config.env from template"
    echo "⚠️  Note: JWT_SECRET_KEY needs to be set"
    echo "   Run: bash generate-jwt-key.sh"
    exit 1
else
    echo "✅ config.env already exists"
fi

# Start PostgreSQL
echo "🐘 Starting PostgreSQL..."
docker-compose up -d

# Wait for database
echo "⏳ Waiting for database to be ready..."
timeout 30 bash -c 'until docker exec company_postgres pg_isready -U postgres 2>/dev/null; do sleep 1; done' || {
    echo "❌ Database failed to start"
    docker-compose logs postgres
    exit 1
}

# Run migrations
echo "📊 Running migrations..."
docker exec -i company_postgres psql -U postgres -d company_db < migrations/001_create_tables.sql

# Verify
echo "✅ Verifying setup..."
TABLES=$(docker exec company_postgres psql -U postgres -d company_db -t -c "SELECT count(*) FROM information_schema.tables WHERE table_schema='test' AND table_name IN ('company', 'events');")
if [ "$TABLES" -eq "2" ]; then
    echo "✅ Schema verified!"
else
    echo "❌ Schema verification failed"
    exit 1
fi

echo ""
echo "✅ Setup complete!"
echo ""
echo "🎯 Next steps:"
echo "   1. Run API: make run"
echo "   2. Or: go run cmd/api/main.go"
echo "   3. Generate token: curl -X POST http://localhost:8080/api/v1/auth/token -H 'Content-Type: application/json' -d '{\"user_id\":\"user1\",\"email\":\"user@example.com\"}'"
echo "   4. Test: curl http://localhost:8080/health"
echo ""
echo "📝 Configuration:"
echo "   Database: localhost:5432"
echo "   Username: postgres"
echo "   Database: company_db"
