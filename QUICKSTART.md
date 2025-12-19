# Quick Start Guide - Быстрый старт за 3 минуты

## Вариант 1: Docker (Рекомендуется) ⚡

### Требования
- Docker Desktop установлен и запущен
- 8GB RAM
- 5GB свободного места

### Шаг 1: Инициализация модулей
```bash
cd "D:\Project-RoadMap\Server Go\microservices"
init-modules.bat
```

### Шаг 2: Запуск
```bash
docker-compose up -d
```

### Шаг 3: Проверка
```bash
# Откройте в браузере
http://localhost:8080/dashboard/  # Traefik Dashboard

# Или проверьте через curl
curl http://localhost/api/auth/health
```

**Готово!** 🎉 Все 5 сервисов запущены.

---

## Вариант 2: Локальная разработка (Для разработчиков) 💻

### Требования
- Go 1.23+
- PostgreSQL 16
- Redis (опционально)
- RabbitMQ (опционально)

### Шаг 1: Инициализация
```bash
cd "D:\Project-RoadMap\Server Go\microservices"

# Инициализация Go модулей
init-modules.bat

# Создание .env файлов
for %%s in (auth-service academic-service roadmap-service user-service notification-service) do (
    copy %%s\.env.example %%s\.env
)
```

### Шаг 2: Создание баз данных
```bash
# Подключитесь к PostgreSQL
psql -U postgres

# Выполните SQL
CREATE DATABASE auth_db;
CREATE DATABASE academic_db;
CREATE DATABASE roadmap_db;
CREATE DATABASE user_db;
CREATE DATABASE notification_db;
\q
```

### Шаг 3: Запуск сервисов

Откройте 5 терминалов:

**Терминал 1:**
```bash
cd auth-service && go run main.go
```

**Терминал 2:**
```bash
cd academic-service && go run main.go
```

**Терминал 3:**
```bash
cd roadmap-service && go run main.go
```

**Терминал 4:**
```bash
cd user-service && go run main.go
```

**Терминал 5:**
```bash
cd notification-service && go run main.go
```

---

## Тестирование API

### 1. Регистрация пользователя
```bash
curl -X POST http://localhost/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@tpu.ru",
    "password": "admin123",
    "role": "admin"
  }'
```

### 2. Получение списка предметов
```bash
curl http://localhost/api/subjects
```

### 3. Создание дорожной карты
```bash
curl -X POST http://localhost/api/roadmaps \
  -H "Content-Type: application/json" \
  -d '{
    "specialization_id": 1,
    "title": "My Learning Path"
  }'
```

---

## Полезные команды

### Docker
```bash
# Остановить все
docker-compose down

# Посмотреть логи
docker-compose logs -f auth-service

# Перезапустить сервис
docker-compose restart auth-service

# Полная очистка
docker-compose down -v
docker system prune -a
```

### Локальная разработка
```bash
# Проверить здоровье сервиса
curl http://localhost:8081/health

# Пересобрать после изменений
cd auth-service
go build -o auth-service.exe .
./auth-service.exe
```

---

## Структура проекта

```
microservices/
├── auth-service/           → :8081
├── academic-service/       → :8082
├── roadmap-service/        → :8083
├── user-service/           → :8084
├── notification-service/   → :8085
├── api-gateway/            → :80 (Traefik)
├── docker-compose.yml
├── init-modules.bat        ← Запустите это первым!
└── README.md
```

---

## Порты

| Сервис | Порт | URL |
|--------|------|-----|
| API Gateway | 80 | http://localhost/api/* |
| Traefik Dashboard | 8080 | http://localhost:8080/dashboard/ |
| Auth Service | 8081 | http://localhost:8081 |
| Academic Service | 8082 | http://localhost:8082 |
| Roadmap Service | 8083 | http://localhost:8083 |
| User Service | 8084 | http://localhost:8084 |
| Notification Service | 8085 | http://localhost:8085 |
| PostgreSQL (auth) | 5433 | localhost:5433 |
| PostgreSQL (academic) | 5434 | localhost:5434 |
| PostgreSQL (roadmap) | 5435 | localhost:5435 |
| PostgreSQL (user) | 5436 | localhost:5436 |
| PostgreSQL (notification) | 5437 | localhost:5437 |
| Redis | 6379 | localhost:6379 |
| RabbitMQ | 5672 | localhost:5672 |
| RabbitMQ Management | 15672 | http://localhost:15672 |

---

## Troubleshooting

### Проблема: "Cannot import packages"
**Решение:**
```bash
init-modules.bat
```

### Проблема: "Port already in use"
**Решение:**
```bash
# Найти процесс
netstat -ano | findstr :8081

# Убить процесс
taskkill /PID <PID> /F
```

### Проблема: Docker не отвечает
**Решение:**
1. Перезапустите Docker Desktop
2. Подождите полной загрузки
3. Попробуйте снова

---

## Следующие шаги

1. ✅ Прочитайте [README.md](README.md) для полной документации
2. ✅ Изучите [API_EXAMPLES.md](API_EXAMPLES.md) для примеров
3. ✅ Посмотрите [ARCHITECTURE.md](ARCHITECTURE.md) для понимания архитектуры
4. ✅ Проверьте [TROUBLESHOOTING.md](TROUBLESHOOTING.md) если возникли проблемы

---

## Важные файлы

| Файл | Назначение |
|------|-----------|
| `init-modules.bat` | Инициализация Go модулей ⚠️ ЗАПУСТИТЕ ПЕРВЫМ |
| `start.bat` | Автоматический запуск всех сервисов |
| `docker-compose.yml` | Конфигурация Docker |
| `Makefile` | Команды для управления (Linux/Mac) |
| `.env.example` | Пример конфигурации |

---

## Видео инструкция (концепт)

1. 0:00 - Установка Docker Desktop
2. 0:30 - Клонирование репозитория
3. 1:00 - Запуск `init-modules.bat`
4. 1:30 - Запуск `docker-compose up -d`
5. 2:00 - Проверка сервисов
6. 2:30 - Первый API запрос
7. 3:00 - Traefik Dashboard

---

**Готово к продакшену?** Проверьте чек-лист в README.md, секция "Production Deployment".

**Нужна помощь?** Смотрите TROUBLESHOOTING.md или создайте issue.

Удачи! 🚀
