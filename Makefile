## RUN APPLICATION
run:
	@echo -e "🚀 Running the application..."
	@go run *.go

## RUN TESTS
test:
	@echo -e "🔍 Running tests..."
	@go test -v ./tests/*

## INSTALL SWAG CLI TOOL & PACKAGES
install_swag:
	@echo -e "📥 Installing Swag CLI and dependencies..."
	@which swag >/dev/null 2>&1 || (echo -e "❌ Swag CLI not found! Installing now..." && go install github.com/swaggo/swag/cmd/swag@latest)
	@echo -e "🔄 Updating project dependencies for Swag..."
	@go mod tidy
	@go mod download
	@echo -e "✅ Swag installation complete!"

## GENERATE API DOCUMENTATION
generate_docs: install_swag
	@echo -e "📜 Generating API documentation using Swag..."
	@swag init
	@echo -e "✅ API documentation generated successfully!"

## DOCKER SERVICES

## Start PostgreSQL and Redis containers
start:
	@chmod +x scripts/start-services.sh
	@bash scripts/start-services.sh

## Stop PostgreSQL and Redis containers
stop:
	@echo -e "🛑 Stopping services..."
	@if command -v docker compose >/dev/null 2>&1; then \
		docker compose down; \
	elif command -v docker-compose >/dev/null 2>&1; then \
		docker-compose down; \
	else \
		echo "❌ No docker-compose found"; \
	fi
	@echo -e "✅ Services stopped."

## View service logs
logs:
	@if command -v docker compose >/dev/null 2>&1; then \
		docker compose logs -f; \
	elif command -v docker-compose >/dev/null 2>&1; then \
		docker-compose logs -f; \
	else \
		echo "❌ No docker-compose found"; \
	fi

## Clean up containers, volumes, and data
clean:
	@echo -e "🧹 Cleaning up containers and volumes..."
	@if command -v docker compose >/dev/null 2>&1; then \
		docker compose down -v; \
	elif command -v docker-compose >/dev/null 2>&1; then \
		docker-compose down -v; \
	else \
		echo "❌ No docker-compose found"; \
	fi
	@echo -e "✅ Cleanup complete. All data has been removed."

## Restart services
restart: stop start