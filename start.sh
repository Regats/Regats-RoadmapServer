#!/bin/bash

echo "=================================="
echo "RoadMap Microservices Starter"
echo "=================================="
echo ""

# Create .env files from examples
echo "Creating environment files..."
for service in auth-service academic-service roadmap-service user-service notification-service; do
    if [ ! -f "$service/.env" ]; then
        cp "$service/.env.example" "$service/.env"
        echo "✓ Created $service/.env"
    else
        echo "✓ $service/.env already exists"
    fi
done

echo ""
echo "Starting all services with Docker Compose..."
docker-compose up -d

echo ""
echo "Waiting for services to be healthy..."
sleep 10

echo ""
echo "Service Status:"
echo "=================================="

# Check each service
services=("auth-service:8081" "academic-service:8082" "roadmap-service:8083" "user-service:8084" "notification-service:8085")

for service in "${services[@]}"; do
    name="${service%%:*}"
    port="${service##*:}"

    if curl -s "http://localhost:$port/health" > /dev/null 2>&1; then
        echo "✓ $name (port $port) - Running"
    else
        echo "✗ $name (port $port) - Not responding"
    fi
done

echo ""
echo "Infrastructure:"
echo "=================================="
echo "✓ Traefik Dashboard: http://localhost:8080/dashboard/"
echo "✓ RabbitMQ Management: http://localhost:15672 (guest/guest)"
echo "✓ API Gateway: http://localhost"

echo ""
echo "API Endpoints:"
echo "=================================="
echo "Auth:         http://localhost/api/auth/*"
echo "Academic:     http://localhost/api/subjects/*"
echo "Roadmap:      http://localhost/api/roadmaps/*"
echo "User:         http://localhost/api/students/*"
echo "Notification: http://localhost/api/notifications/*"

echo ""
echo "Databases:"
echo "=================================="
echo "Auth DB:         localhost:5433"
echo "Academic DB:     localhost:5434"
echo "Roadmap DB:      localhost:5435"
echo "User DB:         localhost:5436"
echo "Notification DB: localhost:5437"

echo ""
echo "To view logs: docker-compose logs -f [service-name]"
echo "To stop all:  docker-compose down"
echo ""
