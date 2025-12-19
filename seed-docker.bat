@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

echo 🌱 Starting database seeding for all microservices (via Docker)...
echo ======================================================================
echo.

REM Check if Docker is running
echo 🔍 Checking if Docker containers are running...
docker compose ps | findstr "Up" >nul
if errorlevel 1 (
    echo ❌ Error: Docker containers are not running
    echo Please start the services first with: docker compose up -d
    exit /b 1
)

echo ✓ Docker containers are running
echo.

REM Wait for databases to be ready
echo ⏳ Waiting for databases to be ready...
timeout /t 8 /nobreak >nul
echo.

REM Get current directory
set "PROJECT_DIR=%cd%"

REM Track failures
set "FAILED_SERVICES="

echo 📝 Note: This may take a few minutes as Go dependencies are downloaded...
echo.

REM Seed Auth Service
call :run_seed "Auth Service" "auth-service" "postgres-auth" "5432" "auth_db" "postgres" "postgres"
echo.

REM Seed Academic Service
call :run_seed "Academic Service" "academic-service" "postgres-academic" "5432" "academic_db" "postgres" "postgres"
echo.

REM Seed User Service
call :run_seed "User Service" "user-service" "postgres-user" "5432" "user_db" "postgres" "postgres"
echo.

REM Seed Roadmap Service
call :run_seed "Roadmap Service" "roadmap-service" "postgres-roadmap" "5432" "roadmap_db" "postgres" "postgres"
echo.

REM Seed Notification Service
call :run_seed "Notification Service" "notification-service" "postgres-notification" "5432" "notification_db" "postgres" "postgres"
echo.

REM Summary
echo ======================================================================
echo 📊 Seeding Summary
echo ======================================================================

if "%FAILED_SERVICES%"=="" (
    echo ✅ All services seeded successfully!
    echo.
    echo 📝 Test credentials:
    echo   Admin:   admin@tpu.ru / admin123
    echo   Tutor:   ivanov.tutor@tpu.ru / tutor123
    echo   Student: student1@tpu.ru / student123
    echo.
    echo 🎉 Your databases are now filled with mock data!
    exit /b 0
) else (
    echo ❌ Failed to seed the following services:
    echo %FAILED_SERVICES%
    echo.
    echo Please check the error messages above for details.
    exit /b 1
)

:run_seed
set "SERVICE_NAME=%~1"
set "SERVICE_DIR=%~2"
set "DB_HOST=%~3"
set "DB_PORT=%~4"
set "DB_NAME=%~5"
set "DB_USER=%~6"
set "DB_PASSWORD=%~7"

echo ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
echo 📦 Seeding %SERVICE_NAME%...
echo ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

docker run --rm ^
    --network roadmap-network ^
    -v "%PROJECT_DIR%\%SERVICE_DIR%:/app" ^
    -w /app/seed ^
    -e DB_HOST=%DB_HOST% ^
    -e DB_PORT=%DB_PORT% ^
    -e DB_NAME=%DB_NAME% ^
    -e DB_USER=%DB_USER% ^
    -e DB_PASSWORD=%DB_PASSWORD% ^
    golang:1.21-alpine ^
    sh -c "go mod download 2>/dev/null || true && go run seed.go"

if errorlevel 1 (
    echo ❌ Failed to seed %SERVICE_NAME%
    set "FAILED_SERVICES=%FAILED_SERVICES% %SERVICE_NAME%"
) else (
    echo ✅ %SERVICE_NAME% seeded successfully
)

goto :eof
