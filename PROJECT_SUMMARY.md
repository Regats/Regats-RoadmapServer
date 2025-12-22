# 🚀 RoadMap Microservices - Полный обзор проекта

Комплексная документация всех аспектов проекта микросервисной архитектуры для образовательных роадмапов.

---

## 📑 Оглавление

1. [Обзор архитектуры](#обзор-архитектуры)
2. [Docker и контейнеризация](#docker-и-контейнеризация)
3. [CI/CD Pipeline](#cicd-pipeline)
4. [Заполнение баз данных](#заполнение-баз-данных)
5. [API документация](#api-документация)
6. [Быстрый старт](#быстрый-старт)

---

## 🏗️ Обзор архитектуры

### Микросервисы

Проект состоит из **5 независимых Go-сервисов**:

```
┌─────────────────────────────────────────────────────────┐
│                    Traefik API Gateway                  │
│                    (Port 80, 443, 8080)                 │
└─────────────────────────────────────────────────────────┘
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
        ▼                   ▼                   ▼
┌───────────────┐   ┌───────────────┐   ┌──────────────┐
│ Auth Service  │   │Academic Svc   │   │Roadmap Svc   │
│   Port 8081   │   │   Port 8082   │   │  Port 8083   │
│               │   │               │   │              │
│ - JWT auth    │   │ - Subjects    │   │ - Roadmaps   │
│ - Register    │   │ - Specializ.  │   │ - WebSocket  │
│ - Login       │   │ - Directions  │   │ - RabbitMQ   │
└───────┬───────┘   └───────┬───────┘   └──────┬───────┘
        │                   │                   │
        ▼                   ▼                   ▼
  ┌─────────┐         ┌─────────┐         ┌─────────┐
  │PostgreSQL│        │PostgreSQL│        │PostgreSQL│
  │  :5433  │         │  :5434  │         │  :5435  │
  └─────────┘         └─────────┘         └─────────┘

        ┌───────────────────┬───────────────────┐
        │                   │                   │
        ▼                   ▼                   ▼
┌───────────────┐   ┌───────────────┐   ┌──────────────┐
│  User Service │   │Notification   │   │ Redis Cache  │
│   Port 8084   │   │    Service    │   │   Port 6379  │
│               │   │   Port 8085   │   │              │
│ - Students    │   │ - Notif.      │   └──────────────┘
│ - Tutors      │   │ - Events      │
│ - Groups      │   │ - Email       │   ┌──────────────┐
└───────┬───────┘   └───────┬───────┘   │  RabbitMQ    │
        │                   │           │   Port 5672  │
        ▼                   ▼           │   Port 15672 │
  ┌─────────┐         ┌─────────┐      └──────────────┘
  │PostgreSQL│        │PostgreSQL│
  │  :5436  │         │  :5437  │
  └─────────┘         └─────────┘
```

### Технологический стек

| Компонент | Технология | Версия |
|-----------|-----------|--------|
| **Backend** | Go | 1.23 |
| **Web Framework** | Fiber v2 | Latest |
| **ORM** | GORM | Latest |
| **Database** | PostgreSQL | 16-alpine |
| **Cache** | Redis | 7-alpine |
| **Message Broker** | RabbitMQ | 3-management-alpine |
| **API Gateway** | Traefik | v2.10 |
| **Container** | Docker | Latest |
| **Orchestration** | Docker Compose | v2+ |
| **CI/CD** | GitHub Actions | - |
| **Authentication** | JWT (golang-jwt) | v5 |
| **Password Hash** | bcrypt | - |

---

## 🐳 Docker и контейнеризация

### Как работает Docker в вашем проекте

#### 1. Multi-Stage Build

Каждый микросервис использует **двухэтапную сборку** для минимизации размера образа:

```dockerfile
# ЭТАП 1: Builder - компиляция
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o service .

# ЭТАП 2: Production - только бинарник
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/service .
EXPOSE 8081
CMD ["./service"]
```

**Результат:**
- Исходный размер с Go toolchain: ~500MB
- Финальный образ: ~15MB (только Alpine + бинарник)

#### 2. Docker Compose оркестрация

**Порядок запуска контейнеров:**

```
1. Создание сети roadmap-network (bridge driver)
   └─ Все контейнеры могут общаться по именам

2. Создание volumes (persistent storage)
   ├─ postgres-auth-data
   ├─ postgres-academic-data
   ├─ postgres-roadmap-data
   ├─ postgres-user-data
   ├─ postgres-notification-data
   ├─ redis-data
   └─ rabbitmq-data

3. Запуск инфраструктуры
   ├─ PostgreSQL контейнеры (5 штук)
   │  └─ Healthcheck: pg_isready каждые 10 секунд
   ├─ Redis
   │  └─ Healthcheck: redis-cli ping
   └─ RabbitMQ
      └─ Healthcheck: rabbitmq-diagnostics ping

4. Ожидание healthy статуса всех зависимостей

5. Запуск сервисов приложения
   ├─ auth-service (depends_on: postgres-auth, redis)
   ├─ academic-service (depends_on: postgres-academic, redis)
   ├─ roadmap-service (depends_on: postgres-roadmap, rabbitmq)
   ├─ user-service (depends_on: postgres-user)
   └─ notification-service (depends_on: postgres-notification, rabbitmq)

6. Запуск Traefik API Gateway
   └─ Автоматическое обнаружение сервисов через Docker labels
```

#### 3. Переменные окружения

Все конфигурации задаются через `.env` файл:

```env
# Database credentials
AUTH_DB_PASSWORD=secure_password_123
ACADEMIC_DB_PASSWORD=secure_password_456
...

# JWT secret
JWT_SECRET=super_secret_key_change_in_production

# SMTP настройки
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```

Docker Compose подставляет эти значения в контейнеры:

```yaml
environment:
  DB_HOST: postgres-auth  # Имя контейнера = DNS имя
  DB_PORT: 5432           # Внутренний порт
  DB_PASSWORD: ${AUTH_DB_PASSWORD}  # Из .env
```

#### 4. Сетевое взаимодействие

**Внутри Docker сети (roadmap-network):**

```
auth-service → postgres-auth:5432  (внутренний порт)
frontend → http://traefik:80/api/auth  (через gateway)
```

**Снаружи Docker сети (с хоста):**

```
Host → localhost:5433 → postgres-auth:5432
Host → localhost:80 → traefik:80 → auth-service:8081
```

**Port Mapping:**
```yaml
ports:
  - "5433:5432"  # ВНЕШНИЙ:ВНУТРЕННИЙ
  # Снаружи: localhost:5433
  # Внутри: postgres-auth:5432
```

#### 5. Volumes (постоянное хранилище)

```yaml
volumes:
  postgres-auth-data:/var/lib/postgresql/data
```

**Где хранятся данные физически:**
- Linux: `/var/lib/docker/volumes/postgres-auth-data/_data`
- Windows: `\\wsl$\docker-desktop-data\data\docker\volumes\`

**Важно:** Даже если удалить контейнер, данные в volume сохраняются!

```bash
# Удалить контейнер (данные остаются)
docker rm postgres-auth

# Удалить volume (УДАЛЯЕТ ВСЕ ДАННЫЕ!)
docker volume rm postgres-auth-data
```

#### 6. Traefik автоматический роутинг

Traefik читает Docker labels и автоматически настраивает маршруты:

```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.auth.rule=PathPrefix(`/api/auth`)"
  - "traefik.http.services.auth.loadbalancer.server.port=8081"
```

**Что происходит:**
1. Traefik обнаруживает контейнер auth-service
2. Создает роутер с правилом: если путь начинается с `/api/auth`
3. Перенаправляет на `auth-service:8081`
4. Если несколько реплик → балансировка нагрузки

---

## 🔄 CI/CD Pipeline

### GitHub Actions Workflow

#### CI (Continuous Integration) - Запуск на Pull Request

```
┌─────────────────────────────────────────────────────┐
│  Trigger: Pull Request → main/develop              │
└─────────────────────────────────────────────────────┘
                        │
        ┌───────────────┼───────────────┐
        │               │               │
        ▼               ▼               ▼
┌───────────┐   ┌───────────┐   ┌──────────┐
│   LINT    │   │   TEST    │   │  BUILD   │
└───────────┘   └───────────┘   └──────────┘
        │               │               │
        │       ┌───────┴───────┐       │
        │       │   SECURITY    │       │
        │       │     SCAN      │       │
        │       └───────────────┘       │
        │                               │
        └───────────────┬───────────────┘
                        ▼
              ┌──────────────────┐
              │  ALL CHECKS PASS │
              │  ✅ Merge Ready  │
              └──────────────────┘
```

**Детали каждого этапа:**

1. **LINT** (golangci-lint)
   - Запускается для всех 5 сервисов параллельно
   - Проверяет: unused vars, formatting, error handling, complexity
   - Timeout: 5 минут на сервис

2. **TEST** (Unit Tests + Coverage)
   ```yaml
   # Поднимает тестовую БД
   services:
     postgres:
       image: postgres:16-alpine
       env:
         POSTGRES_PASSWORD: postgres

   # Запускает тесты
   go test -v -race -coverprofile=coverage.out ./...

   # Загружает coverage в Codecov
   codecov-action@v3
   ```

3. **BUILD** (Docker Images)
   - Собирает все 5 образов (БЕЗ push в registry)
   - Проверяет что Dockerfile корректны
   - Использует GitHub Actions cache для ускорения

4. **SECURITY** (Trivy Scanner)
   - Сканирует файловую систему на уязвимости
   - Проверяет зависимости на известные CVE
   - Загружает результаты в GitHub Security Tab

#### CD (Continuous Deployment) - Запуск на Push в main

```
┌──────────────────────────────────────────────────────┐
│  Trigger: Push → main/master                        │
└──────────────────────────────────────────────────────┘
                        │
                        ▼
        ┌───────────────────────────────┐
        │   BUILD & PUSH TO REGISTRY    │
        │                               │
        │  ├─ auth-service:latest       │
        │  ├─ academic-service:latest   │
        │  ├─ roadmap-service:latest    │
        │  ├─ user-service:latest       │
        │  └─ notification-service:latest│
        └───────────────┬───────────────┘
                        │
                        ▼
        ┌───────────────────────────────┐
        │   COPY FILES TO SERVER        │
        │   (via SSH/SCP)               │
        │                               │
        │  ├─ docker-compose.yml        │
        │  ├─ deploy.sh                 │
        │  ├─ .env.production           │
        │  └─ api-gateway/              │
        └───────────────┬───────────────┘
                        │
                        ▼
        ┌───────────────────────────────┐
        │   SSH TO SERVER & DEPLOY      │
        │                               │
        │  1. docker login ghcr.io      │
        │  2. export IMAGE_PREFIX=...   │
        │  3. chmod +x deploy.sh        │
        │  4. ./deploy.sh               │
        └───────────────┬───────────────┘
                        │
                        ▼
            ┌───────────────────────┐
            │   deploy.sh ACTIONS   │
            │                       │
            │  1. docker compose pull│
            │  2. docker compose down│
            │  3. docker compose up -d│
            │  4. Health checks     │
            └───────────┬───────────┘
                        │
                        ▼
        ┌───────────────────────────────┐
        │   VERIFY DEPLOYMENT           │
        │                               │
        │  - Check container status     │
        │  - Verify health endpoints    │
        │  - Send notification          │
        └───────────────────────────────┘
```

### Что происходит на production сервере

```bash
# 1. deploy.sh скачивает новые образы
docker compose pull

# Output:
# [+] Pulling auth-service
# [+] Pulling academic-service
# ... (все 5 сервисов)

# 2. Останавливает старые контейнеры
docker compose down

# 3. Запускает новые контейнеры
docker compose up -d

# 4. Проверяет здоровье
docker compose ps
# NAME                STATUS              HEALTH
# auth-service        Up 30 seconds       healthy
# academic-service    Up 25 seconds       healthy
# ...
```

### Зависимости между этапами

```
CI Pipeline:
  lint ──┐
  test ──┼──► Все должны пройти для merge
  build ─┤
  security─┘

CD Pipeline:
  build → push → file-transfer → deploy → verify
    ↓       ↓         ↓            ↓        ↓
  Образы  GHCR  SSH копирование  Docker  Health
  собраны        на сервер        запуск  проверка
```

### Секреты GitHub Actions

```
Настройка: Settings → Secrets and variables → Actions

ОБЯЗАТЕЛЬНЫЕ:
├─ SERVER_HOST=45.12.34.56
├─ SERVER_USER=deploy
├─ SSH_PRIVATE_KEY=-----BEGIN RSA PRIVATE KEY-----...
└─ GITHUB_TOKEN (автоматический)

ОПЦИОНАЛЬНЫЕ:
├─ SERVER_PORT=22
└─ DEPLOY_PATH=/opt/roadmap
```

### Кэширование для ускорения

```yaml
# Docker layer cache
cache-from: type=gha
cache-to: type=gha,mode=max

# Go modules cache
uses: actions/cache@v3
with:
  path: |
    ~/go/pkg/mod
    ~/.cache/go-build
  key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
```

**Результат:** Повторные сборки в 3-5 раз быстрее!

---

## 💾 Заполнение баз данных

### Автоматический скрипт (seed-docker.sh)

```bash
# Запуск контейнеров
docker-compose up -d

# Ожидание готовности БД
sleep 30

# Заполнение всех баз
./seed-docker.sh
```

**Что происходит внутри:**

```bash
# Для каждого сервиса:
1. Копирование seed/ в контейнер
   docker cp ./auth-service/seed auth-service:/app/seed

2. Запуск Go seed скрипта внутри контейнера
   docker exec auth-service sh -c "
     cd /app/seed && \
     go mod init seed && \
     go mod tidy && \
     go run .
   "

3. Seed скрипт:
   - Подключается к БД
   - Запускает миграции (создание таблиц)
   - Очищает старые данные (опционально)
   - Вставляет mock данные
```

### Что заполняется

#### Auth Service (18 пользователей)
```
2 админа:
  ├─ admin@tpu.ru / admin123
  └─ superadmin@tpu.ru / super123

5 преподавателей:
  ├─ ivanov.tutor@tpu.ru / tutor123
  ├─ petrova.tutor@tpu.ru / tutor123
  └─ ...

10 студентов:
  ├─ student1@tpu.ru / student123
  ├─ student2@tpu.ru / student123
  └─ ...

1 неактивный:
  └─ inactive@tpu.ru / test123
```

#### Academic Service
```
4 уровня образования (Бакалавриат, Магистратура, Специалитет, Аспирантура)
4 формы обучения (Очная, Заочная, Очно-заочная, Дистанционная)
8 направлений подготовки (Computer Science, Software Engineering, ...)
14 специализаций (Software Dev, Web Dev, Mobile Dev, ...)
30 предметов (Математика, Алгоритмы, Базы данных, ML, ...)
25+ связей предмет-специализация (семестр, кредиты, тип)
```

#### User Service
```
5 инженерных школ
7 кафедр
11 учебных групп (8И11-8И51, МАГ-11, МАГ-21, ...)
15 базовых пользователей TPU
10 студентов (с привязкой к группам)
5 преподавателей (с сайтами)
```

#### Notification Service
```
Только схема БД (таблицы пустые):
  ├─ notifications
  ├─ email_logs
  └─ events
```

### Ручное заполнение

```bash
# Подключиться к БД
docker exec -it postgres-auth psql -U postgres -d auth_db

# SQL запросы
SELECT * FROM users WHERE role = 'admin';
INSERT INTO users (email, password, role) VALUES (...);

# Или через SQL файл
docker exec -i postgres-auth psql -U postgres -d auth_db < custom-seed.sql
```

---

## 📘 API документация (Swagger)

### Структура OpenAPI спецификации

```yaml
openapi: 3.0.3
info:
  title: RoadMap Microservices API
  version: 1.0.0

servers:
  - url: http://localhost
  - url: http://your-production-domain.com

# 60+ endpoints, сгруппированных по тегам:
tags:
  - Authentication (4 endpoints)
  - Subjects (5 endpoints)
  - Specializations (5 endpoints)
  - Training Directions (5 endpoints)
  - Relation Types (3 endpoints)
  - Roadmaps (6 endpoints)
  - WebSocket (1 endpoint)
  - Students (5 endpoints)
  - Tutors (5 endpoints)
  - Groups (5 endpoints)
  - Notifications (7 endpoints)
  - Events (2 endpoints)
  - Email (2 endpoints)
  - Health (5 endpoints)

components:
  securitySchemes:
    BearerAuth: JWT токен

  schemas:
    # 25+ моделей данных с полными описаниями
    User, Subject, Specialization, Roadmap,
    Student, Tutor, Notification, Event, ...
```

### Просмотр документации

#### Вариант 1: Swagger UI в Docker

```bash
docker run -d -p 8090:8080 \
  -e SWAGGER_JSON=/swagger/swagger.yaml \
  -v $(pwd)/swagger.yaml:/swagger/swagger.yaml \
  swaggerapi/swagger-ui

# Откройте: http://localhost:8090
```

#### Вариант 2: Online редактор

1. https://editor.swagger.io
2. Скопируйте содержимое `swagger.yaml`
3. Автоматический рендеринг

#### Вариант 3: Redoc (красивый альтернативный UI)

```bash
docker run -d -p 8091:80 \
  -e SPEC_URL=/swagger/swagger.yaml \
  -v $(pwd)/swagger.yaml:/usr/share/nginx/html/swagger/swagger.yaml \
  redocly/redoc
```

### Тестирование через Swagger UI

```
1. Откройте http://localhost:8090

2. Получите JWT токен:
   POST /api/auth/login
   Body: {"email": "admin@tpu.ru", "password": "admin123"}
   Response: {"token": "eyJ...", "user": {...}}

3. Авторизуйтесь:
   Нажмите "Authorize" → Вставьте: Bearer eyJ...

4. Тестируйте endpoints:
   GET /api/subjects → Try it out → Execute
   POST /api/roadmaps → Заполните body → Execute
```

### Генерация клиентов

```bash
# TypeScript Axios
openapi-generator-cli generate \
  -i swagger.yaml \
  -g typescript-axios \
  -o ./frontend/src/api

# Python
openapi-generator-cli generate \
  -i swagger.yaml \
  -g python \
  -o ./python-client

# Использование в React:
import { AuthenticationApi, Configuration } from './api';

const api = new AuthenticationApi(
  new Configuration({ basePath: 'http://localhost' })
);

const { data } = await api.loginUser({
  email: 'admin@tpu.ru',
  password: 'admin123'
});
```

---

## 🚀 Быстрый старт

### Локальная разработка

```bash
# 1. Клонировать репозиторий
git clone <your-repo>
cd microservices

# 2. Настроить переменные окружения
cp .env.example .env
# Отредактируйте .env (пароли БД, JWT secret, SMTP)

# 3. Запустить все сервисы
docker-compose up -d

# 4. Дождаться готовности (30-60 секунд)
docker-compose logs -f | grep "ready to accept connections"

# 5. Заполнить базы данных
./seed-docker.sh

# 6. Проверить health endpoints
curl http://localhost/api/auth/health
curl http://localhost/api/subjects/health
curl http://localhost/api/roadmaps/health
curl http://localhost/api/students/health
curl http://localhost/api/notifications/health

# 7. Открыть Swagger UI
docker run -d -p 8090:8080 \
  -v $(pwd)/swagger.yaml:/swagger/swagger.yaml \
  -e SWAGGER_JSON=/swagger/swagger.yaml \
  swaggerapi/swagger-ui

# Откройте: http://localhost:8090
```

### Production деплой

```bash
# На локальной машине:

# 1. Настроить GitHub Secrets
#    Settings → Secrets → Actions
#    Добавить: SERVER_HOST, SERVER_USER, SSH_PRIVATE_KEY

# 2. Создать .env.production на сервере
#    /opt/roadmap/.env.production

# 3. Push в main ветку
git add .
git commit -m "Deploy to production"
git push origin main

# GitHub Actions автоматически:
# - Соберет Docker образы
# - Загрузит в GitHub Container Registry
# - Скопирует файлы на сервер
# - Запустит deploy.sh
# - Проверит health статус
```

### Мониторинг и отладка

```bash
# Логи всех сервисов
docker-compose logs -f

# Логи конкретного сервиса
docker-compose logs -f auth-service

# Статус контейнеров
docker-compose ps

# Использование ресурсов
docker stats

# Подключение к БД
docker exec -it postgres-auth psql -U postgres -d auth_db

# RabbitMQ Management UI
http://localhost:15672  (guest / your_password)

# Traefik Dashboard
http://localhost:8080
```

---

## 📂 Структура созданных файлов

```
microservices/
├── swagger.yaml                # OpenAPI 3.0 спецификация (60+ endpoints)
├── SWAGGER_GUIDE.md           # Руководство по использованию Swagger
├── seed-docker.sh             # Автоматическое заполнение всех БД
├── DATABASE_SEEDING.md        # Подробная документация по seeding
├── PROJECT_SUMMARY.md         # Этот файл - полный обзор проекта
│
├── docker-compose.yml         # Оркестрация 5 сервисов + инфраструктура
├── deploy.sh                  # Production деплой скрипт
├── .env.production            # Production переменные окружения
│
├── .github/workflows/
│   ├── ci.yml                # CI pipeline (lint, test, build, security)
│   └── deploy.yml            # CD pipeline (build, push, deploy)
│
├── auth-service/
│   ├── Dockerfile            # Multi-stage build
│   ├── main.go              # Fiber app, 4 endpoints
│   ├── handlers/auth.go     # JWT auth logic
│   ├── models/user.go       # User model + bcrypt
│   └── seed/seed.go         # 18 тестовых пользователей
│
├── academic-service/
│   ├── Dockerfile
│   ├── models/models.go     # 7 моделей (Subject, Specialization, ...)
│   ├── handlers/            # CRUD для каждой модели
│   └── seed/seed.go         # 30 предметов, 14 специализаций
│
├── roadmap-service/
│   ├── Dockerfile
│   ├── models/models.go     # Roadmap, RoadmapNode (JSONB)
│   ├── handlers/roadmap.go  # CRUD + publish
│   └── handlers/websocket.go # Real-time collaboration
│
├── user-service/
│   ├── Dockerfile
│   ├── models/models.go     # Student, Tutor, Group (UUID keys)
│   ├── handlers/            # CRUD для студентов, преподавателей
│   └── seed/seed.go         # 10 студентов, 5 преподавателей
│
├── notification-service/
│   ├── Dockerfile
│   ├── models/models.go     # Notification, Event, EmailLog
│   ├── handlers/            # Notifications, Events, Email
│   └── rabbitmq/            # RabbitMQ consumer
│
└── api-gateway/
    ├── traefik.yml          # Traefik main config
    └── dynamic.yml          # Routing rules + CORS
```

---

## 📊 Статистика проекта

```
Сервисы:              5 микросервисов
Базы данных:          5 PostgreSQL + 1 Redis + 1 RabbitMQ
API Endpoints:        60+ REST + 1 WebSocket
Модели данных:        25+ Go structs
Docker образов:       12 контейнеров
Seed данных:          100+ записей
Строк кода:           ~5000 Go LOC
CI/CD Jobs:           8 GitHub Actions jobs
Документация:         5 markdown файлов + OpenAPI
```

---

## 🎯 Основные возможности

✅ **Полная микросервисная архитектура** с независимыми сервисами
✅ **JWT аутентификация** с ролями (admin, tutor, student)
✅ **PostgreSQL для каждого сервиса** (database per service pattern)
✅ **Redis кэширование** для улучшения производительности
✅ **RabbitMQ** для асинхронной коммуникации
✅ **Traefik API Gateway** с автоматическим роутингом
✅ **WebSocket** для real-time collaboration
✅ **CI/CD pipeline** с автоматическим тестированием и деплоем
✅ **Health checks** для всех сервисов
✅ **Docker multi-stage builds** для минимальных образов
✅ **Seed скрипты** с тестовыми данными
✅ **OpenAPI/Swagger документация** для всех endpoints
✅ **CORS настройки** для фронтенд интеграции
✅ **Soft delete** поддержка в моделях
✅ **Миграции** через GORM AutoMigrate

---

## 🔒 Безопасность

- **Bcrypt** для хэширования паролей (cost=14)
- **JWT токены** с 24-часовым lifetime
- **Environment variables** для секретов (не hardcoded)
- **CORS whitelist** для разрешенных origins
- **SQL injection защита** через GORM ORM
- **Trivy сканер** для обнаружения уязвимостей
- **Health checks** для раннего обнаружения проблем

---

## 📚 Дополнительные ресурсы

### Документация созданная для вас:

1. **swagger.yaml** - Полная OpenAPI спецификация
2. **SWAGGER_GUIDE.md** - Как использовать Swagger UI
3. **DATABASE_SEEDING.md** - Как заполнить БД
4. **PROJECT_SUMMARY.md** - Этот файл (общий обзор)

### Внешние ресурсы:

- [Go Fiber Documentation](https://docs.gofiber.io/)
- [GORM Documentation](https://gorm.io/docs/)
- [Docker Documentation](https://docs.docker.com/)
- [Traefik Documentation](https://doc.traefik.io/traefik/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [OpenAPI Specification](https://swagger.io/specification/)

---

## 💡 Следующие шаги

1. **Запустите проект локально:**
   ```bash
   docker-compose up -d
   ./seed-docker.sh
   ```

2. **Откройте Swagger UI:**
   ```bash
   docker run -d -p 8090:8080 \
     -v $(pwd)/swagger.yaml:/swagger/swagger.yaml \
     -e SWAGGER_JSON=/swagger/swagger.yaml \
     swaggerapi/swagger-ui
   ```

3. **Протестируйте API через Swagger:**
   - http://localhost:8090
   - Login через `/api/auth/login`
   - Получите JWT токен
   - Авторизуйтесь через "Authorize"
   - Тестируйте endpoints

4. **Настройте CI/CD:**
   - Добавьте GitHub Secrets (SERVER_HOST, SSH_PRIVATE_KEY)
   - Push в main для автоматического деплоя

5. **Интегрируйте с фронтендом:**
   - Используйте OpenAPI Generator для клиента
   - Или делайте fetch/axios запросы на `http://localhost`

---

**Автор:** RoadMap Microservices Team
**Дата:** 2025-12-22
**Версия:** 1.0.0

Удачи в разработке! 🚀
