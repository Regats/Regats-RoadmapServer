#!/bin/bash

# Pre-commit checks for RoadMap Microservices
# Run this before committing to catch issues early

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}🔍 Running pre-commit checks...${NC}"
echo "======================================"

FAILED_CHECKS=0

# Check 1: Verify no .env files are staged
echo -e "${YELLOW}Checking for .env files...${NC}"
if git diff --cached --name-only | grep -q "\.env$"; then
    echo -e "${RED}❌ ERROR: .env files are staged for commit!${NC}"
    echo "Please unstage them: git reset HEAD .env"
    FAILED_CHECKS=$((FAILED_CHECKS + 1))
else
    echo -e "${GREEN}✅ No .env files staged${NC}"
fi

# Check 2: Verify no secrets in code
echo -e "${YELLOW}Checking for potential secrets...${NC}"
if git diff --cached | grep -iE "(password|secret|api_key|token).*=.*['\"][^'\"]{10,}"; then
    echo -e "${RED}❌ WARNING: Potential secrets found in staged files!${NC}"
    echo "Please review and remove any hardcoded secrets"
    FAILED_CHECKS=$((FAILED_CHECKS + 1))
else
    echo -e "${GREEN}✅ No obvious secrets detected${NC}"
fi

# Check 3: Go mod tidy
echo -e "${YELLOW}Checking go.mod files...${NC}"
for service in auth-service academic-service roadmap-service user-service notification-service; do
    if [ -f "$service/go.mod" ]; then
        cd "$service"
        go mod tidy
        if ! git diff --exit-code go.mod go.sum > /dev/null 2>&1; then
            echo -e "${YELLOW}⚠️  $service: go.mod or go.sum needs tidying${NC}"
            git add go.mod go.sum
        fi
        cd ..
    fi
done
echo -e "${GREEN}✅ go.mod files are tidy${NC}"

# Check 4: Check for large files
echo -e "${YELLOW}Checking for large files...${NC}"
if git diff --cached --name-only | while read file; do
    if [ -f "$file" ]; then
        size=$(stat -c%s "$file" 2>/dev/null || stat -f%z "$file" 2>/dev/null)
        if [ "$size" -gt 1048576 ]; then  # 1MB
            echo -e "${RED}❌ $file is larger than 1MB ($size bytes)${NC}"
            exit 1
        fi
    fi
done; then
    FAILED_CHECKS=$((FAILED_CHECKS + 1))
else
    echo -e "${GREEN}✅ No large files detected${NC}"
fi

# Check 5: Verify docker-compose files are valid
echo -e "${YELLOW}Validating docker-compose files...${NC}"
for compose_file in docker-compose.yml docker-compose.prod.yml; do
    if [ -f "$compose_file" ]; then
        if docker compose -f "$compose_file" config > /dev/null 2>&1; then
            echo -e "${GREEN}✅ $compose_file is valid${NC}"
        else
            echo -e "${RED}❌ $compose_file has syntax errors${NC}"
            FAILED_CHECKS=$((FAILED_CHECKS + 1))
        fi
    fi
done

# Check 6: Run basic tests (optional, uncomment if you have tests)
# echo -e "${YELLOW}Running tests...${NC}"
# for service in auth-service academic-service roadmap-service user-service notification-service; do
#     if [ -d "$service" ]; then
#         cd "$service"
#         if go test ./... > /dev/null 2>&1; then
#             echo -e "${GREEN}✅ $service tests passed${NC}"
#         else
#             echo -e "${RED}❌ $service tests failed${NC}"
#             FAILED_CHECKS=$((FAILED_CHECKS + 1))
#         fi
#         cd ..
#     fi
# done

# Summary
echo "======================================"
if [ $FAILED_CHECKS -eq 0 ]; then
    echo -e "${GREEN}✅ All pre-commit checks passed!${NC}"
    echo -e "${GREEN}Safe to commit and push 🚀${NC}"
    exit 0
else
    echo -e "${RED}❌ $FAILED_CHECKS check(s) failed${NC}"
    echo -e "${RED}Please fix the issues before committing${NC}"
    exit 1
fi
