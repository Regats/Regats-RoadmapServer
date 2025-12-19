#!/bin/bash

# Debug script for production deployment

echo "========================================="
echo "🔍 Deployment Debug Information"
echo "========================================="

# Check environment variables
echo ""
echo "📋 Environment Variables:"
echo "REGISTRY: ${REGISTRY:-ghcr.io}"
echo "IMAGE_PREFIX: ${IMAGE_PREFIX:-NOT SET}"
echo "TAG: ${TAG:-latest}"

# Check if .env file exists
echo ""
echo "📄 .env file:"
if [ -f .env ]; then
    echo "✅ .env file exists"
    echo "Contents (without sensitive data):"
    grep -v "PASSWORD\|SECRET" .env || echo "No non-sensitive variables found"
else
    echo "❌ .env file NOT found!"
fi

# Check docker compose file
echo ""
echo "📦 Docker Compose File:"
if [ -f docker-compose.prod.yml ]; then
    echo "✅ docker-compose.prod.yml exists"
else
    echo "❌ docker-compose.prod.yml NOT found!"
fi

# Check what images docker-compose is trying to use
echo ""
echo "🐳 Images that docker-compose will try to use:"
docker compose -f docker-compose.prod.yml config | grep "image:" | head -10

# Check running containers
echo ""
echo "📊 Running Containers:"
docker compose -f docker-compose.prod.yml ps

# Check container logs for services
echo ""
echo "📜 Recent logs for services:"
for service in auth-service academic-service roadmap-service user-service notification-service; do
    echo ""
    echo "--- $service ---"
    docker compose -f docker-compose.prod.yml logs --tail=10 $service 2>&1 || echo "No logs available"
done

# Try to pull images manually
echo ""
echo "🔄 Attempting to pull images:"
FULL_IMAGE="${REGISTRY:-ghcr.io}/${IMAGE_PREFIX:-yourorg/roadmap}-auth:${TAG:-latest}"
echo "Trying to pull: $FULL_IMAGE"
docker pull "$FULL_IMAGE" 2>&1 | head -5

echo ""
echo "========================================="
echo "✅ Debug information collected"
echo "========================================="
