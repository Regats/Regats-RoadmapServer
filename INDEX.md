# Microservices Documentation Index

Полная документация микросервисной архитектуры RoadMap System.

---

## 🚀 Быстрый старт

| Файл | Описание | Время |
|------|----------|-------|
| **[QUICKSTART.md](QUICKSTART.md)** | Запуск за 3 минуты | ⚡ 3 мин |

---

## 📖 Основная документация

| Файл | Описание |
|------|----------|
| **[README.md](README.md)** | Полная документация проекта |
| **[ARCHITECTURE.md](ARCHITECTURE.md)** | Архитектура микросервисов |
| **[API_EXAMPLES.md](API_EXAMPLES.md)** | Примеры использования API |

---

## 🔧 Решение проблем

| Файл | Описание |
|------|----------|
| **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)** | Решение типовых проблем |
| **[SOLUTION_SUMMARY.md](SOLUTION_SUMMARY.md)** | Решение проблемы с импортами |

---

## 🛠️ Скрипты и утилиты

### Инициализация

| Файл | Платформа | Назначение |
|------|-----------|------------|
| `init-modules.bat` | Windows | Инициализация Go модулей |
| `init-modules.sh` | Linux/Mac | Инициализация Go модулей |

### Запуск

| Файл | Платформа | Назначение |
|------|-----------|------------|
| `start.bat` | Windows | Автоматический запуск всех сервисов |
| `start.sh` | Linux/Mac | Автоматический запуск всех сервисов |

### Проверка

| Файл | Платформа | Назначение |
|------|-----------|------------|
| `check-ready.bat` | Windows | Проверка готовности системы |
| `check-ready.sh` | Linux/Mac | Проверка готовности системы |

### Сборка

| Файл | Назначение |
|------|------------|
| `Makefile` | Команды управления (Linux/Mac) |
| `docker-compose.yml` | Оркестрация Docker контейнеров |

---

## 📁 Структура проекта

```
microservices/
│
├── 📚 Документация
│   ├── INDEX.md (этот файл)
│   ├── README.md
│   ├── QUICKSTART.md
│   ├── ARCHITECTURE.md
│   ├── API_EXAMPLES.md
│   ├── TROUBLESHOOTING.md
│   └── SOLUTION_SUMMARY.md
│
├── 🔧 Скрипты
│   ├── init-modules.bat/sh
│   ├── start.bat/sh
│   ├── check-ready.bat/sh
│   ├── Makefile
│   └── docker-compose.yml
│
├── 🏗️ Инфраструктура
│   ├── api-gateway/
│   │   ├── traefik.yml
│   │   └── dynamic.yml
│   └── shared/
│       ├── middleware/
│       ├── utils/
│       └── config/
│
└── 🚀 Микросервисы
    ├── auth-service/ (порт 8081)
    ├── academic-service/ (порт 8082)
    ├── roadmap-service/ (порт 8083)
    ├── user-service/ (порт 8084)
    └── notification-service/ (порт 8085)
```

---

## 🎯 Сценарии использования

### Первый запуск

1. **[QUICKSTART.md](QUICKSTART.md)** - быстрый старт
2. Выполнить: `init-modules.bat`
3. Выполнить: `docker-compose up -d`

### Локальная разработка

1. **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)** - раздел "Локальная разработка"
2. Настроить PostgreSQL локально
3. Запустить сервисы через `go run main.go`

### Работа с API

1. **[API_EXAMPLES.md](API_EXAMPLES.md)** - все примеры
2. Использовать curl или Postman
3. Проверить WebSocket соединения

### Решение проблем

1. **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)** - поиск решения
2. Запустить `check-ready.bat` для диагностики
3. **[SOLUTION_SUMMARY.md](SOLUTION_SUMMARY.md)** - если проблема с импортами

### Понимание архитектуры

1. **[ARCHITECTURE.md](ARCHITECTURE.md)** - изучить дизайн
2. **[README.md](README.md)** - детали реализации
3. Исходный код сервисов

---

## 📊 Сервисы

### 1. Auth Service (8081)
- **Назначение:** Аутентификация и авторизация
- **Технологии:** JWT, bcrypt
- **API:** `/api/auth/*`
- **Документация:** [README.md](README.md#1-auth-service-port-8081)

### 2. Academic Service (8082)
- **Назначение:** Академические данные
- **Технологии:** GORM, PostgreSQL
- **API:** `/api/subjects/*`, `/api/specializations/*`
- **Документация:** [README.md](README.md#2-academic-service-port-8082)

### 3. Roadmap Service (8083)
- **Назначение:** Дорожные карты
- **Технологии:** WebSocket, GORM
- **API:** `/api/roadmaps/*`, `/ws/roadmap/:id`
- **Документация:** [README.md](README.md#3-roadmap-service-port-8083)

### 4. User Management Service (8084)
- **Назначение:** Управление пользователями
- **Технологии:** UUID, GORM
- **API:** `/api/students/*`, `/api/tutors/*`
- **Документация:** [README.md](README.md#4-user-management-service-port-8084)

### 5. Notification Service (8085)
- **Назначение:** Уведомления и email
- **Технологии:** RabbitMQ, Email
- **API:** `/api/notifications/*`, `/api/email/*`
- **Документация:** [README.md](README.md#5-notification-service-port-8085)

---

## 🔗 Инфраструктура

| Компонент | Порт | URL | Назначение |
|-----------|------|-----|------------|
| **Traefik Gateway** | 80 | http://localhost | API Gateway |
| **Traefik Dashboard** | 8080 | http://localhost:8080/dashboard/ | Мониторинг |
| **RabbitMQ Management** | 15672 | http://localhost:15672 | Очереди (guest/guest) |
| **Redis** | 6379 | localhost:6379 | Кеширование |
| **PostgreSQL (auth)** | 5433 | localhost:5433 | БД аутентификации |
| **PostgreSQL (academic)** | 5434 | localhost:5434 | БД академических данных |
| **PostgreSQL (roadmap)** | 5435 | localhost:5435 | БД дорожных карт |
| **PostgreSQL (user)** | 5436 | localhost:5436 | БД пользователей |
| **PostgreSQL (notification)** | 5437 | localhost:5437 | БД уведомлений |

---

## 📝 Часто задаваемые вопросы

### Как начать?
→ **[QUICKSTART.md](QUICKSTART.md)**

### Ошибка импорта модулей?
→ **[SOLUTION_SUMMARY.md](SOLUTION_SUMMARY.md)**

### Как использовать API?
→ **[API_EXAMPLES.md](API_EXAMPLES.md)**

### Как работает архитектура?
→ **[ARCHITECTURE.md](ARCHITECTURE.md)**

### Проблемы при запуске?
→ **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)**

### Как развернуть в production?
→ **[README.md](README.md)**, раздел "Production Deployment"

---

## 🎓 Обучающие материалы

### Для новичков
1. **[QUICKSTART.md](QUICKSTART.md)** - начните здесь
2. **[API_EXAMPLES.md](API_EXAMPLES.md)** - попробуйте примеры
3. **[README.md](README.md)** - узнайте больше

### Для разработчиков
1. **[ARCHITECTURE.md](ARCHITECTURE.md)** - изучите архитектуру
2. **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)** - настройте локально
3. Исходный код сервисов

### Для DevOps
1. `docker-compose.yml` - конфигурация
2. `Dockerfile` в каждом сервисе
3. **[README.md](README.md)**, раздел "Production"

---

## 🚦 Порядок чтения

### Минимальный (5 минут)
```
QUICKSTART.md → start.bat → готово!
```

### Рекомендуемый (30 минут)
```
1. QUICKSTART.md
2. README.md (обзор)
3. API_EXAMPLES.md
4. При проблемах → TROUBLESHOOTING.md
```

### Полный (2-3 часа)
```
1. INDEX.md (этот файл)
2. QUICKSTART.md
3. README.md (полностью)
4. ARCHITECTURE.md
5. API_EXAMPLES.md
6. TROUBLESHOOTING.md
7. SOLUTION_SUMMARY.md
8. Исходный код сервисов
```

---

## 📞 Поддержка

При возникновении проблем:
1. Проверьте **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)**
2. Запустите `check-ready.bat`
3. Проверьте логи: `docker-compose logs -f <service>`
4. Создайте issue в репозитории

---

## 🎯 Версия

**v1.0.0** - Полная микросервисная архитектура
- 5 микросервисов
- API Gateway (Traefik)
- 5 отдельных БД
- WebSocket поддержка
- Docker Compose

---

## 📜 Лицензия

Этот проект является частью RoadMap System.

**Создано:** 2025
**Обновлено:** 2025-12-19

---

## 🗺️ Навигация

- [← Вернуться к README](README.md)
- [→ Быстрый старт](QUICKSTART.md)
- [→ Решение проблем](TROUBLESHOOTING.md)
- [→ Примеры API](API_EXAMPLES.md)
- [→ Архитектура](ARCHITECTURE.md)

---

**Успехов в разработке!** 🚀
