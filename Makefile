.PHONY: help setup start stop restart logs clean build test health

help:
	@echo "RoadMap Microservices - Available Commands"
	@echo "==========================================="
	@echo "make setup      - Create .env files from examples"
	@echo "make start      - Start all services"
	@echo "make stop       - Stop all services"
	@echo "make restart    - Restart all services"
	@echo "make logs       - Show logs (all services)"
	@echo "make logs-auth  - Show auth service logs"
	@echo "make logs-academic - Show academic service logs"
	@echo "make logs-roadmap  - Show roadmap service logs"
	@echo "make logs-user     - Show user service logs"
	@echo "make logs-notif    - Show notification service logs"
	@echo "make health     - Check service health"
	@echo "make clean      - Remove all containers and volumes"
	@echo "make build      - Build all services"
	@echo "make test       - Run tests (future)"

setup:
	@echo "Creating environment files..."
	@for service in auth-service academic-service roadmap-service user-service notification-service; do \
		if [ ! -f $$service/.env ]; then \
			cp $$service/.env.example $$service/.env; \
			echo "✓ Created $$service/.env"; \
		fi; \
	done

start: setup
	@echo "Starting all services..."
	docker-compose up -d
	@echo ""
	@echo "Services started! Check health with: make health"

stop:
	@echo "Stopping all services..."
	docker-compose down

restart:
	@echo "Restarting all services..."
	docker-compose restart

logs:
	docker-compose logs -f

logs-auth:
	docker-compose logs -f auth-service

logs-academic:
	docker-compose logs -f academic-service

logs-roadmap:
	docker-compose logs -f roadmap-service

logs-user:
	docker-compose logs -f user-service

logs-notif:
	docker-compose logs -f notification-service

health:
	@echo "Checking service health..."
	@echo ""
	@curl -s http://localhost:8081/health && echo "" || echo "✗ Auth Service not responding"
	@curl -s http://localhost:8082/health && echo "" || echo "✗ Academic Service not responding"
	@curl -s http://localhost:8083/health && echo "" || echo "✗ Roadmap Service not responding"
	@curl -s http://localhost:8084/health && echo "" || echo "✗ User Service not responding"
	@curl -s http://localhost:8085/health && echo "" || echo "✗ Notification Service not responding"

clean:
	@echo "Removing all containers and volumes..."
	docker-compose down -v
	@echo "Cleaned!"

build:
	@echo "Building all services..."
	docker-compose build

test:
	@echo "Running tests (not implemented yet)..."
