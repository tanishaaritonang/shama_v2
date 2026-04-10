#!/bin/bash

echo "🚀 Starting Gin Boilerplate services..."

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
  echo "❌ Error: Docker is not running. Please start Docker first."
  exit 1
fi

# Check if docker-compose is available
if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
  echo "❌ Error: docker-compose is not installed."
  exit 1
fi

# Determine compose command
if docker compose version &> /dev/null; then
  COMPOSE_CMD="docker compose"
else
  COMPOSE_CMD="docker-compose"
fi

# Start services
echo "📦 Starting PostgreSQL and Redis..."
$COMPOSE_CMD up -d

# Wait for PostgreSQL to be ready
echo "⏳ Waiting for PostgreSQL to be ready..."
RETRIES=30
until docker exec gin-boilerplate-postgres pg_isready -U postgres > /dev/null 2>&1; do
  RETRIES=$((RETRIES - 1))
  if [ $RETRIES -eq 0 ]; then
    echo "❌ PostgreSQL failed to start within the timeout period."
    exit 1
  fi
  echo "   Waiting... ($RETRIES retries left)"
  sleep 2
done

echo "✅ PostgreSQL is ready!"

# Wait for Redis to be ready
echo "⏳ Waiting for Redis to be ready..."
until docker exec gin-boilerplate-redis redis-cli ping | grep -q PONG; do
  sleep 1
done

echo "✅ Redis is ready!"

echo ""
echo "🎉 All services are up and running!"
echo ""
echo "📋 Next steps:"
echo "   1. Start the app:  make run  (or: go run main.go)"
echo "   2. Stop services:    make stop"
echo "   3. View logs:        make logs"
echo "   4. Clean up:         make clean"
echo ""
