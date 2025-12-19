# Troubleshooting Guide - Решение проблем с импортами

## Проблема: "Cannot import packages"

### Симптомы
```
cannot find package "auth-service/models"
cannot find package "auth-service/database"
```

### Решение

#### Вариант 1: Автоматическая инициализация (Рекомендуется)

**Windows:**
```bash
cd "D:\Project-RoadMap\Server Go\microservices"
init-modules.bat
```

**Linux/Mac:**
```bash
cd "D:\Project-RoadMap\Server Go\microservices"
chmod +x init-modules.sh
./init-modules.sh
```

Этот скрипт автоматически:
1. Загрузит все зависимости
2. Создаст go.sum файлы
3. Проверит корректность модулей

#### Вариант 2: Ручная инициализация

Для каждого сервиса выполните:

```bash
# Auth Service
cd auth-service
go mod tidy
go mod download
cd ..

# Academic Service
cd academic-service
go mod tidy
go mod download
cd ..

# Roadmap Service
cd roadmap-service
go mod tidy
go mod download
cd ..

# User Service
cd user-service
go mod tidy
go mod download
cd ..

# Notification Service
cd notification-service
go mod tidy
go mod download
cd ..
```

#### Вариант 3: Использование Docker (Пропускает локальную сборку)

Docker сам загрузит все зависимости при сборке:

```bash
docker-compose build
docker-compose up -d
```

---

## Проблема: "go: cannot find main module"

### Причина
Вы находитесь не в директории сервиса.

### Решение
```bash
# Убедитесь, что вы в правильной директории
cd auth-service
go run main.go
```

---

## Проблема: "missing go.sum entry"

### Причина
Файл go.sum не синхронизирован с go.mod.

### Решение
```bash
cd <service-name>
go mod tidy
```

---

## Проблема: Медленная загрузка зависимостей

### Причина
Go загружает модули из интернета.

### Решение
Используйте Go proxy (уже настроен по умолчанию):
```bash
go env -w GOPROXY=https://proxy.golang.org,direct
```

Или используйте прямую загрузку:
```bash
go env -w GOPROXY=direct
```

---

## Локальная разработка без Docker

Если вы хотите запускать сервисы локально (без Docker):

### Шаг 1: Установите зависимости

```bash
# Установите PostgreSQL локально
# Windows: https://www.postgresql.org/download/windows/
# Linux: sudo apt-get install postgresql
# Mac: brew install postgresql

# Установите Redis
# Windows: https://github.com/microsoftarchive/redis/releases
# Linux: sudo apt-get install redis-server
# Mac: brew install redis

# Установите RabbitMQ (опционально)
# Windows: https://www.rabbitmq.com/download.html
# Linux: sudo apt-get install rabbitmq-server
# Mac: brew install rabbitmq
```

### Шаг 2: Создайте базы данных

```sql
-- Подключитесь к PostgreSQL
psql -U postgres

-- Создайте базы данных
CREATE DATABASE auth_db;
CREATE DATABASE academic_db;
CREATE DATABASE roadmap_db;
CREATE DATABASE user_db;
CREATE DATABASE notification_db;

-- Выход
\q
```

### Шаг 3: Настройте .env файлы

Для каждого сервиса:
```bash
cd auth-service
cp .env.example .env
```

Отредактируйте `.env`:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=auth_db
SERVER_PORT=8081
JWT_SECRET=your-secret-key
```

### Шаг 4: Инициализируйте модули

```bash
cd microservices
init-modules.bat  # Windows
./init-modules.sh # Linux/Mac
```

### Шаг 5: Запустите сервисы

Откройте 5 терминалов и в каждом:

**Терминал 1 - Auth Service:**
```bash
cd auth-service
go run main.go
```

**Терминал 2 - Academic Service:**
```bash
cd academic-service
go run main.go
```

**Терминал 3 - Roadmap Service:**
```bash
cd roadmap-service
go run main.go
```

**Терминал 4 - User Service:**
```bash
cd user-service
go run main.go
```

**Терминал 5 - Notification Service:**
```bash
cd notification-service
go run main.go
```

### Шаг 6: Проверка

```bash
curl http://localhost:8081/health  # Auth
curl http://localhost:8082/health  # Academic
curl http://localhost:8083/health  # Roadmap
curl http://localhost:8084/health  # User
curl http://localhost:8085/health  # Notification
```

---

## Проблема: Port already in use

### Симптомы
```
bind: address already in use
```

### Решение

**Windows:**
```bash
# Найти процесс на порту 8081
netstat -ano | findstr :8081

# Убить процесс (замените PID на номер из вывода выше)
taskkill /PID <PID> /F
```

**Linux/Mac:**
```bash
# Найти процесс
lsof -i :8081

# Убить процесс
kill -9 <PID>
```

---

## Проблема: Database connection refused

### Причина
PostgreSQL не запущен или недоступен.

### Решение

**Docker:**
```bash
# Проверьте, что PostgreSQL контейнеры запущены
docker ps | grep postgres

# Перезапустите если нужно
docker-compose restart postgres-auth
```

**Локально:**
```bash
# Windows
net start postgresql-x64-16

# Linux
sudo systemctl start postgresql

# Mac
brew services start postgresql
```

---

## Проблема: Cannot connect to Docker daemon

### Причина
Docker Desktop не запущен.

### Решение
1. Запустите Docker Desktop
2. Дождитесь полной загрузки
3. Попробуйте снова:
   ```bash
   docker-compose up -d
   ```

---

## Проблема: Build takes too long

### Причина
Docker скачивает все зависимости каждый раз.

### Решение

Используйте Docker layer caching:
```bash
# Первая сборка (долгая)
docker-compose build

# Последующие сборки будут быстрее
# Только если изменились go.mod/go.sum
docker-compose build --parallel
```

---

## Проблема: IDE (VS Code/GoLand) не видит импорты

### Причина
IDE не знает о Go модулях.

### Решение

**VS Code:**
1. Откройте каждый сервис как отдельный проект
2. Или используйте workspace:

Создайте `microservices.code-workspace`:
```json
{
  "folders": [
    {"path": "auth-service"},
    {"path": "academic-service"},
    {"path": "roadmap-service"},
    {"path": "user-service"},
    {"path": "notification-service"}
  ]
}
```

3. Установите Go расширение
4. Выполните команду: `Go: Install/Update Tools`

**GoLand:**
1. File → Open → Выберите папку сервиса
2. GoLand автоматически распознает go.mod
3. Если нет: File → Settings → Go → Go Modules → Enable Go modules integration

---

## Проблема: "vendor" folder conflicts

### Причина
Старые зависимости в vendor/.

### Решение
```bash
# Удалите vendor если есть
rm -rf vendor/

# Используйте только go.mod
go mod tidy
```

---

## Быстрая диагностика

Запустите этот скрипт для проверки всего:

**Windows (check-health.bat):**
```batch
@echo off
echo Checking Go installation...
go version || echo Go not installed!

echo.
echo Checking Docker...
docker --version || echo Docker not installed!

echo.
echo Checking Docker Compose...
docker-compose --version || echo Docker Compose not installed!

echo.
echo Checking PostgreSQL...
psql --version || echo PostgreSQL not installed (optional for local dev)!

echo.
echo Checking if services are running...
curl -s http://localhost:8081/health && echo Auth Service: OK || echo Auth Service: DOWN
curl -s http://localhost:8082/health && echo Academic Service: OK || echo Academic Service: DOWN
curl -s http://localhost:8083/health && echo Roadmap Service: OK || echo Roadmap Service: DOWN
curl -s http://localhost:8084/health && echo User Service: OK || echo User Service: DOWN
curl -s http://localhost:8085/health && echo Notification Service: OK || echo Notification Service: DOWN
```

---

## Получение помощи

Если проблема не решена:

1. **Проверьте логи:**
   ```bash
   docker-compose logs -f <service-name>
   ```

2. **Проверьте версии:**
   ```bash
   go version  # Должна быть 1.23+
   docker --version
   docker-compose --version
   ```

3. **Очистите и пересоберите:**
   ```bash
   docker-compose down -v
   docker-compose build --no-cache
   docker-compose up -d
   ```

4. **Проверьте свободное место:**
   ```bash
   docker system df
   docker system prune  # Очистить неиспользуемые образы
   ```

---

## Полезные команды

```bash
# Посмотреть все запущенные контейнеры
docker ps

# Посмотреть логи всех сервисов
docker-compose logs -f

# Войти в контейнер
docker exec -it auth-service sh

# Пересобрать один сервис
docker-compose up -d --build auth-service

# Остановить все
docker-compose down

# Удалить все (включая volumes)
docker-compose down -v

# Проверить здоровье сервисов
make health  # Если используете Makefile
```

---

## Контрольный список перед запуском

- [ ] Go 1.23+ установлен
- [ ] Docker Desktop запущен
- [ ] Порты 80, 5433-5437, 6379, 5672, 15672 свободны
- [ ] Выполнена команда `init-modules.bat` или `init-modules.sh`
- [ ] Созданы .env файлы из .env.example
- [ ] Достаточно места на диске (минимум 5GB)

Все готово? Запускайте:
```bash
docker-compose up -d
```
