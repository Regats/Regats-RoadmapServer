#!/bin/bash

# Deployment script for RoadMap Microservices
# This script should be run on the production server

set -e  # Exit on error

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${GREEN}🚀 Starting deployment...${NC}"
echo "======================================"

# Configuration
PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKUP_DIR="${PROJECT_DIR}/backups"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
COMPOSE_FILE="${PROJECT_DIR}/docker-compose.prod.yml"

# Export environment variables for docker-compose
export REGISTRY="${REGISTRY:-ghcr.io}"
export IMAGE_PREFIX="${IMAGE_PREFIX}"
export TAG="${TAG:-latest}"

# Create backup directory if it doesn't exist
mkdir -p "${BACKUP_DIR}"

# Function to log messages
log() {
    echo -e "${GREEN}[$(date +'%Y-%m-%d %H:%M:%S')]${NC} $1"
}

error() {
    echo -e "${RED}[$(date +'%Y-%m-%d %H:%M:%S')] ERROR:${NC} $1"
}

warning() {
    echo -e "${YELLOW}[$(date +'%Y-%m-%d %H:%M:%S')] WARNING:${NC} $1"
}

# Check if docker is installed
if ! command -v docker &> /dev/null; then
    error "Docker is not installed!"
    exit 1
fi

# Check if docker compose is installed
if ! command -v docker compose &> /dev/null; then
    error "Docker Compose is not installed!"
    exit 1
fi

log "Checking current deployment status..."
log "Using compose file: ${COMPOSE_FILE}"
log "Registry: ${REGISTRY}"
log "Image prefix: ${IMAGE_PREFIX}"
docker compose -f "${COMPOSE_FILE}" ps

# Backup current database volumes (optional but recommended)
log "Creating database backup..."
BACKUP_FILE="${BACKUP_DIR}/db_backup_${TIMESTAMP}.tar.gz"

if docker compose -f "${COMPOSE_FILE}" ps | grep -q "Up"; then
    warning "Backing up databases..."
    docker compose -f "${COMPOSE_FILE}" exec -T postgres-auth pg_dumpall -U postgres > "${BACKUP_DIR}/auth_${TIMESTAMP}.sql" || true
    docker compose -f "${COMPOSE_FILE}" exec -T postgres-academic pg_dumpall -U postgres > "${BACKUP_DIR}/academic_${TIMESTAMP}.sql" || true
    docker compose -f "${COMPOSE_FILE}" exec -T postgres-roadmap pg_dumpall -U postgres > "${BACKUP_DIR}/roadmap_${TIMESTAMP}.sql" || true
    docker compose -f "${COMPOSE_FILE}" exec -T postgres-user pg_dumpall -U postgres > "${BACKUP_DIR}/user_${TIMESTAMP}.sql" || true
    docker compose -f "${COMPOSE_FILE}" exec -T postgres-notification pg_dumpall -U postgres > "${BACKUP_DIR}/notification_${TIMESTAMP}.sql" || true

    tar -czf "${BACKUP_FILE}" "${BACKUP_DIR}"/*.sql 2>/dev/null || true
    rm -f "${BACKUP_DIR}"/*.sql

    log "Backup created: ${BACKUP_FILE}"
else
    warning "Services are not running, skipping backup"
fi

# Pull latest images
log "Pulling latest Docker images..."
docker compose -f "${COMPOSE_FILE}" pull

# Stop old containers (with graceful shutdown)
log "Stopping old containers..."
docker compose -f "${COMPOSE_FILE}" down --remove-orphans

# Start new containers
log "Starting new containers..."
docker compose -f "${COMPOSE_FILE}" up -d

# Wait for services to be healthy
log "Waiting for services to be ready..."
sleep 10

# Check if all services are running
log "Verifying deployment..."
if docker compose -f "${COMPOSE_FILE}" ps | grep -q "Up"; then
    log "✅ Services are running"
else
    error "❌ Some services failed to start"
    docker compose -f "${COMPOSE_FILE}" logs --tail=50
    exit 1
fi

# Health check
log "Running health checks..."
HEALTH_CHECK_FAILED=0

for service in auth-service academic-service roadmap-service user-service notification-service; do
    SERVICE_PORT=""
    case $service in
        auth-service) SERVICE_PORT=8081 ;;
        academic-service) SERVICE_PORT=8082 ;;
        roadmap-service) SERVICE_PORT=8083 ;;
        user-service) SERVICE_PORT=8084 ;;
        notification-service) SERVICE_PORT=8085 ;;
    esac

    if curl -sf "http://localhost:${SERVICE_PORT}/health" > /dev/null 2>&1; then
        log "✅ $service is healthy"
    else
        error "❌ $service health check failed"
        HEALTH_CHECK_FAILED=1
    fi
done

# Cleanup old images and volumes
log "Cleaning up old Docker images..."
docker image prune -af --filter "until=24h"

# Cleanup old backups (keep last 7 days)
log "Cleaning up old backups..."
find "${BACKUP_DIR}" -name "db_backup_*.tar.gz" -mtime +7 -delete

# Final status
echo "======================================"
if [ $HEALTH_CHECK_FAILED -eq 0 ]; then
    log "🎉 Deployment completed successfully!"
    docker compose -f "${COMPOSE_FILE}" ps
    exit 0
else
    error "⚠️  Deployment completed with warnings"
    docker compose -f "${COMPOSE_FILE}" logs --tail=100
    exit 1
fi
