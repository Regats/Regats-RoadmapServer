@echo off
echo ==================================
echo RoadMap Microservices Starter
echo ==================================
echo.

REM Check if Go modules are initialized
set NEED_INIT=0
for %%s in (auth-service academic-service roadmap-service user-service notification-service) do (
    if not exist "%%s\go.sum" (
        set NEED_INIT=1
    )
)

if %NEED_INIT%==1 (
    echo [33mGo modules not initialized. Running init-modules.bat...[0m
    echo.
    call init-modules.bat
    if %errorlevel% neq 0 (
        echo [31mFailed to initialize modules![0m
        pause
        exit /b 1
    )
    echo.
)

echo Creating environment files...
for %%s in (auth-service academic-service roadmap-service user-service notification-service) do (
    if not exist "%%s\.env" (
        copy "%%s\.env.example" "%%s\.env" >nul
        echo [32m✓[0m Created %%s\.env
    ) else (
        echo [32m✓[0m %%s\.env already exists
    )
)

echo.
echo Starting all services with Docker Compose...
docker-compose up -d

echo.
echo Waiting for services to be healthy...
timeout /t 10 /nobreak >nul

echo.
echo Service Status:
echo ==================================

curl -s http://localhost:8081/health >nul 2>&1
if %errorlevel%==0 (
    echo [32m✓[0m auth-service ^(port 8081^) - Running
) else (
    echo [31m✗[0m auth-service ^(port 8081^) - Not responding
)

curl -s http://localhost:8082/health >nul 2>&1
if %errorlevel%==0 (
    echo [32m✓[0m academic-service ^(port 8082^) - Running
) else (
    echo [31m✗[0m academic-service ^(port 8082^) - Not responding
)

curl -s http://localhost:8083/health >nul 2>&1
if %errorlevel%==0 (
    echo [32m✓[0m roadmap-service ^(port 8083^) - Running
) else (
    echo [31m✗[0m roadmap-service ^(port 8083^) - Not responding
)

curl -s http://localhost:8084/health >nul 2>&1
if %errorlevel%==0 (
    echo [32m✓[0m user-service ^(port 8084^) - Running
) else (
    echo [31m✗[0m user-service ^(port 8084^) - Not responding
)

curl -s http://localhost:8085/health >nul 2>&1
if %errorlevel%==0 (
    echo [32m✓[0m notification-service ^(port 8085^) - Running
) else (
    echo [31m✗[0m notification-service ^(port 8085^) - Not responding
)

echo.
echo Infrastructure:
echo ==================================
echo [32m✓[0m Traefik Dashboard: http://localhost:8080/dashboard/
echo [32m✓[0m RabbitMQ Management: http://localhost:15672 ^(guest/guest^)
echo [32m✓[0m API Gateway: http://localhost

echo.
echo API Endpoints:
echo ==================================
echo Auth:         http://localhost/api/auth/*
echo Academic:     http://localhost/api/subjects/*
echo Roadmap:      http://localhost/api/roadmaps/*
echo User:         http://localhost/api/students/*
echo Notification: http://localhost/api/notifications/*

echo.
echo Databases:
echo ==================================
echo Auth DB:         localhost:5433
echo Academic DB:     localhost:5434
echo Roadmap DB:      localhost:5435
echo User DB:         localhost:5436
echo Notification DB: localhost:5437

echo.
echo To view logs: docker-compose logs -f [service-name]
echo To stop all:  docker-compose down
echo.

pause
