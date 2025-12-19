#!/bin/bash

echo "🌱 Starting database seeding for all microservices..."
echo "=================================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if services are running
echo "🔍 Checking if Docker containers are running..."
if ! docker-compose ps | grep -q "Up"; then
    echo -e "${RED}❌ Error: Docker containers are not running${NC}"
    echo "Please start the services first with: docker-compose up -d"
    exit 1
fi

echo -e "${GREEN}✓ Docker containers are running${NC}"
echo ""

# Wait for databases to be ready
echo "⏳ Waiting for databases to be ready..."
sleep 5
echo ""

# Function to run seed script
run_seed() {
    local service=$1
    local service_path=$2

    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo -e "${YELLOW}📦 Seeding $service...${NC}"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

    cd "$service_path" || exit 1

    if [ ! -d "seed" ]; then
        echo -e "${RED}❌ Seed directory not found for $service${NC}"
        cd - > /dev/null || exit
        return 1
    fi

    cd seed || exit 1

    if go run seed.go; then
        echo -e "${GREEN}✅ $service seeded successfully${NC}"
        cd - > /dev/null || exit
        cd - > /dev/null || exit
        return 0
    else
        echo -e "${RED}❌ Failed to seed $service${NC}"
        cd - > /dev/null || exit
        cd - > /dev/null || exit
        return 1
    fi
}

# Track failures
FAILED_SERVICES=()

# Seed services in correct order (respecting dependencies)
# 1. Auth Service (no dependencies)
if ! run_seed "Auth Service" "auth-service"; then
    FAILED_SERVICES+=("Auth Service")
fi
echo ""

# 2. Academic Service (no dependencies)
if ! run_seed "Academic Service" "academic-service"; then
    FAILED_SERVICES+=("Academic Service")
fi
echo ""

# 3. User Service (no dependencies on other services)
if ! run_seed "User Service" "user-service"; then
    FAILED_SERVICES+=("User Service")
fi
echo ""

# 4. Roadmap Service (depends on Academic Service for specialization IDs)
if ! run_seed "Roadmap Service" "roadmap-service"; then
    FAILED_SERVICES+=("Roadmap Service")
fi
echo ""

# 5. Notification Service (depends on Auth Service for user IDs)
if ! run_seed "Notification Service" "notification-service"; then
    FAILED_SERVICES+=("Notification Service")
fi
echo ""

# Summary
echo "=================================================="
echo "📊 Seeding Summary"
echo "=================================================="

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
