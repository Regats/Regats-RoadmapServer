#!/bin/bash

echo "🌱 Starting database seeding for all microservices (via Docker)..."
echo "======================================================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if services are running
echo "🔍 Checking if Docker containers are running..."
if ! docker compose ps | grep -q "Up"; then
    echo -e "${RED}❌ Error: Docker containers are not running${NC}"
    echo "Please start the services first with: docker compose up -d"
    exit 1
fi

echo -e "${GREEN}✓ Docker containers are running${NC}"
echo ""

# Wait for databases to be ready
echo "⏳ Waiting for databases to be ready..."
sleep 8
echo ""

# Get the absolute path to the project directory
PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Function to run seed script via Docker
run_seed_docker() {
    local service_name=$1
    local service_dir=$2
    local db_host=$3
    local db_port=$4
    local db_name=$5
    local db_user=$6
    local db_password=$7

    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo -e "${YELLOW}📦 Seeding $service_name...${NC}"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

    # Run seed script in a temporary Docker container
    docker run --rm \
        --network roadmap-network \
        -v "${PROJECT_DIR}/${service_dir}:/app" \
        -w /app/seed \
        -e DB_HOST="$db_host" \
        -e DB_PORT="$db_port" \
        -e DB_NAME="$db_name" \
        -e DB_USER="$db_user" \
        -e DB_PASSWORD="$db_password" \
        golang:1.21-alpine \
        sh -c "go mod download 2>/dev/null || true && go run seed.go"

    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ $service_name seeded successfully${NC}"
        return 0
    else
        echo -e "${RED}❌ Failed to seed $service_name${NC}"
        return 1
    fi
}

# Track failures
FAILED_SERVICES=()

# Seed services in correct order
echo "📝 Note: This may take a few minutes as Go dependencies are downloaded..."
echo ""

# 1. Auth Service
if ! run_seed_docker \
    "Auth Service" \
    "auth-service" \
    "postgres-auth" \
    "5432" \
    "auth_db" \
    "postgres" \
    "postgres"; then
    FAILED_SERVICES+=("Auth Service")
fi
echo ""

# 2. Academic Service
if ! run_seed_docker \
    "Academic Service" \
    "academic-service" \
    "postgres-academic" \
    "5432" \
    "academic_db" \
    "postgres" \
    "postgres"; then
    FAILED_SERVICES+=("Academic Service")
fi
echo ""

# 3. User Service
if ! run_seed_docker \
    "User Service" \
    "user-service" \
    "postgres-user" \
    "5432" \
    "user_db" \
    "postgres" \
    "postgres"; then
    FAILED_SERVICES+=("User Service")
fi
echo ""

# 4. Roadmap Service
if ! run_seed_docker \
    "Roadmap Service" \
    "roadmap-service" \
    "postgres-roadmap" \
    "5432" \
    "roadmap_db" \
    "postgres" \
    "postgres"; then
    FAILED_SERVICES+=("Roadmap Service")
fi
echo ""

# 5. Notification Service
if ! run_seed_docker \
    "Notification Service" \
    "notification-service" \
    "postgres-notification" \
    "5432" \
    "notification_db" \
    "postgres" \
    "postgres"; then
    FAILED_SERVICES+=("Notification Service")
fi
echo ""

# Summary
echo "======================================================================"
echo "📊 Seeding Summary"
echo "======================================================================"

if [ ${#FAILED_SERVICES[@]} -eq 0 ]; then
    echo -e "${GREEN}✅ All services seeded successfully!${NC}"
    echo ""
    echo "📝 Test credentials:"
    echo "  Admin:   admin@tpu.ru / admin123"
    echo "  Tutor:   ivanov.tutor@tpu.ru / tutor123"
    echo "  Student: student1@tpu.ru / student123"
    echo ""
    echo "🎉 Your databases are now filled with mock data!"
    exit 0
else
    echo -e "${RED}❌ Failed to seed the following services:${NC}"
    for service in "${FAILED_SERVICES[@]}"; do
        echo "  - $service"
    done
    echo ""
    echo "Please check the error messages above for details."
    exit 1
fi
