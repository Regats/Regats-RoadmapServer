#!/bin/bash
# Script to seed all databases in Docker environment

set -e  # Exit on error

echo "🌱 Starting database seeding process..."

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Function to run seed in a service container
seed_service() {
    local service=$1
    echo -e "${BLUE}Seeding ${service}...${NC}"

    # Copy seed directory into container
    docker cp ./${service}/seed ${service}:/app/seed 2>/dev/null || true

    # Run seed inside container
    docker exec ${service} sh -c "
        cd /app/seed && \
        go mod init seed 2>/dev/null || true && \
        go mod tidy 2>/dev/null || true && \
        go run .
    " || {
        echo -e "${RED}Failed to seed ${service}${NC}"
        return 1
    }

    echo -e "${GREEN}✅ ${service} seeded successfully${NC}"
}

# Wait for all databases to be healthy
echo "⏳ Waiting for databases to be ready..."
sleep 10

# Check if containers are running
if ! docker ps | grep -q "postgres-auth"; then
    echo -e "${RED}Error: Containers are not running. Please run 'docker-compose up -d' first.${NC}"
    exit 1
fi

# Seed each service
echo ""
echo "==================== SEEDING DATABASES ===================="
echo ""

seed_service "auth-service"
seed_service "academic-service"
seed_service "user-service"
seed_service "notification-service"

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✅ All databases seeded successfully!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

echo "📝 Seeded data summary:"
echo "  - Auth Service: 2 admins, 5 tutors, 10 students"
echo "  - Academic Service: 4 qualification levels, 8 training directions, 14 specializations, 30 subjects"
echo "  - User Service: 5 schools, 7 departments, 11 groups, 15 base users"
echo "  - Notification Service: Database schema ready"
echo ""
echo "🔐 Test credentials:"
echo "  Admin: admin@tpu.ru / admin123"
echo "  Tutor: ivanov.tutor@tpu.ru / tutor123"
echo "  Student: student1@tpu.ru / student123"
