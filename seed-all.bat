@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

echo 🌱 Starting database seeding for all microservices...
echo ==================================================
echo.

REM Check if Docker is running
echo 🔍 Checking if Docker containers are running...
docker-compose ps | findstr "Up" >nul
if errorlevel 1 (
    echo ❌ Error: Docker containers are not running
    echo Please start the services first with: docker-compose up -d
    exit /b 1
)

echo ✓ Docker containers are running
echo.

REM Wait for databases to be ready
echo ⏳ Waiting for databases to be ready...
timeout /t 5 /nobreak >nul
echo.

REM Track failures
set "FAILED_SERVICES="

REM Function to run seed script
call :run_seed "Auth Service" "auth-service"
echo.

call :run_seed "Academic Service" "academic-service"
echo.

call :run_seed "User Service" "user-service"
echo.

call :run_seed "Roadmap Service" "roadmap-service"
echo.

call :run_seed "Notification Service" "notification-service"
echo.

REM Summary
echo ==================================================
echo 📊 Seeding Summary
echo ==================================================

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
set "SERVICE_PATH=%~2"

echo ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
echo 📦 Seeding %SERVICE_NAME%...
echo ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

cd "%SERVICE_PATH%" 2>nul
if errorlevel 1 (
    echo ❌ Service directory not found: %SERVICE_PATH%
    set "FAILED_SERVICES=%FAILED_SERVICES% %SERVICE_NAME%"
    cd ..
    goto :eof
)

if not exist "seed" (
    echo ❌ Seed directory not found for %SERVICE_NAME%
    set "FAILED_SERVICES=%FAILED_SERVICES% %SERVICE_NAME%"
    cd ..
    goto :eof
)

cd seed

go run seed.go
if errorlevel 1 (
    echo ❌ Failed to seed %SERVICE_NAME%
    set "FAILED_SERVICES=%FAILED_SERVICES% %SERVICE_NAME%"
    cd ..\..
    goto :eof
)

echo ✅ %SERVICE_NAME% seeded successfully
cd ..\..
goto :eof
