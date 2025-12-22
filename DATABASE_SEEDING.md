# 🌱 Database Seeding Guide

Руководство по заполнению баз данных тестовыми данными (моками).

## 📋 Содержание

- [Быстрый старт](#быстрый-старт)
- [Методы заполнения](#методы-заполнения)
- [Заполненные данные](#заполненные-данные)
- [Ручное заполнение](#ручное-заполнение)
- [Проверка данных](#проверка-данных)

## ⚡ Быстрый старт

### На локальной машине

```bash
# 1. Запустите контейнеры
docker-compose up -d

# 2. Дождитесь готовности БД (30-60 секунд)
docker-compose logs -f | grep "database system is ready"

# 3. Запустите скрипт заполнения
./seed-docker.sh
```

### На production сервере

```bash
# SSH подключение к серверу
ssh user@your-server-ip

# Переход в директорию проекта
cd /opt/roadmap

# Запуск заполнения
./seed-docker.sh
```

## 📚 Методы заполнения

### Метод 1: Автоматический скрипт (Рекомендуется)

**Преимущества:**
- Заполняет все базы одной командой
- Автоматическая проверка готовности контейнеров
- Цветной вывод прогресса
- Показывает summary заполненных данных

**Использование:**
```bash
./seed-docker.sh
```

**Что происходит внутри:**
1. Проверка запущенных контейнеров
2. Ожидание готовности PostgreSQL
3. Копирование seed директорий в контейнеры
4. Выполнение `go run .` в каждой seed директории
5. Вывод статистики и тестовых credentials

---

### Метод 2: Заполнение отдельного сервиса

Если нужно заполнить только один сервис:

```bash
# Auth Service
docker exec auth-service sh -c "cd /app/seed && go run ."

# Academic Service
docker exec academic-service sh -c "cd /app/seed && go run ."

# User Service
docker exec user-service sh -c "cd /app/seed && go run ."

# Notification Service (только схема, без seed данных)
# Таблицы создаются автоматически при миграции
```

---

### Метод 3: Запуск seed локально (для разработки)

```bash
# Установите переменные окружения
export DB_HOST=localhost
export DB_PORT=5433  # Для auth-service
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=auth_db

# Запустите seed
cd auth-service/seed
go run .
```

**Порты для разных сервисов:**
- Auth: 5433
- Academic: 5434
- Roadmap: 5435
- User: 5436
- Notification: 5437

---

## 📊 Заполненные данные

### Auth Service (Аутентификация)

**Таблица:** `users`

| Категория | Количество | Email | Пароль |
|-----------|------------|-------|---------|
| Администраторы | 2 | admin@tpu.ru<br>superadmin@tpu.ru | admin123<br>super123 |
| Преподаватели | 5 | ivanov.tutor@tpu.ru<br>petrova.tutor@tpu.ru<br>sidorov.tutor@tpu.ru<br>kuznetsova.tutor@tpu.ru<br>smirnov.tutor@tpu.ru | tutor123 |
| Студенты | 10 | student1-10@tpu.ru | student123 |
| Неактивные | 1 | inactive@tpu.ru | test123 |

**Всего:** 18 пользователей

**Особенности:**
- Пароли хешированы с bcrypt (cost=14)
- Поле `role`: admin, tutor, student
- Поле `is_active`: true/false
- Soft delete поддерживается (deleted_at)

---

### Academic Service (Академические данные)

#### Qualification Levels (Уровни образования)
| ID | Название | Название EN |
|----|----------|-------------|
| 1 | Бакалавриат | Bachelor |
| 2 | Магистратура | Master |
| 3 | Специалитет | Specialist |
| 4 | Аспирантура | Postgraduate |

#### Education Types (Формы обучения)
| ID | Название |
|----|----------|
| 1 | Очная |
| 2 | Заочная |
| 3 | Очно-заочная |
| 4 | Дистанционная |

#### Training Directions (Направления подготовки)
**8 направлений:**
- Computer Science (4 года, Бакалавриат)
- Software Engineering (4 года, Бакалавриат)
- Information Systems and Technologies (4 года, Бакалавриат)
- Applied Mathematics and Computer Science (4 года, Бакалавриат)
- Data Science and Machine Learning (2 года, Магистратура)
- Cybersecurity (5 лет, Специалитет)
- Artificial Intelligence (2 года, Магистратура)
- Industrial Automation (4 года, Бакалавриат)

#### Specializations (Специализации)
**14 специализаций:**
- Software Development
- Web Development
- Mobile Development
- Game Development
- DevOps Engineering
- Cloud Computing
- Data Science
- Machine Learning
- Artificial Intelligence
- Cybersecurity
- Network Engineering
- Database Administration
- UI/UX Design
- Quality Assurance

#### Subjects (Предметы)
**30 дисциплин:**
- Математика: Математический анализ, Линейная алгебра, Дискретная математика, Теория вероятностей
- CS: Алгоритмы, Структуры данных, ООП, Базы данных
- Web: HTML/CSS, JavaScript, React, Node.js
- Mobile: Kotlin, Swift, React Native
- DevOps: Docker, Kubernetes, CI/CD
- Data: Python, ML, Deep Learning, Computer Vision
- Security: Network Security, Cryptography
- Project: Software Engineering, Agile, Testing

#### Subject-Specialization Relations
**25+ связей** предметов со специализациями, включая:
- Семестр изучения
- Количество кредитов
- Тип связи (обязательная, по выбору, практика, проект, диплом)

---

### User Service (Пользователи и группы)

#### Engineering Schools (Инженерные школы)
**5 школ:**
- School of Information Technologies and Robotics
- School of Nuclear Science and Engineering
- School of Advanced Manufacturing Technologies
- School of Earth Sciences and Engineering
- School of Petroleum and Natural Gas Engineering

#### Departments (Кафедры)
**7 кафедр:**
- Software Engineering
- Information Systems
- Computer Science
- Cybersecurity
- Artificial Intelligence
- Data Science
- Robotics and Mechatronics

#### Groups (Учебные группы)
**11 групп:**
- **Бакалавриат:** 8И11, 8И21, 8И31, 8И41, 8И51 (очная форма)
- **Бакалавриат заочная:** 8И12, 8И22
- **Магистратура:** МАГ-11, МАГ-21, МАГ-31, МАГ-41

#### Base TPU Users (Базовые пользователи)
**15 пользователей:**
- 10 студентов (Иванов, Петрова, Сидоров, и др.)
- 5 преподавателей (Кузнецов, Смирнова, и др.)

**Поля:**
- UUID (primary key)
- ФИО (first_name, last_name, middle_name)
- Login, Email
- Timestamps

#### Students
**10 студентов:**
- Связь с base_tpu_users через UUID
- student_id_number (автоинкремент)
- education_type_id (очная/заочная)
- group_id (привязка к группе)

#### Tutors
**5 преподавателей:**
- Связь с base_tpu_users через UUID
- personal_website_url (опционально)

---

### Notification Service (Уведомления)

**Таблицы создаются автоматически при миграции:**

#### Notifications
- user_id (FK)
- type, title, message
- is_read (boolean)
- metadata (JSONB)
- Soft delete

#### Email Logs
- to, subject, body
- status (success/failed)
- error, sent_at

#### Events
- event_type (indexed)
- entity_id, user_id
- data (JSONB)
- created_at

**Seed данные:** Не предзаполняются, создаются динамически приложением.

---

## 🔧 Ручное заполнение

### Прямой доступ к PostgreSQL

```bash
# Auth Service
docker exec -it postgres-auth psql -U postgres -d auth_db

# Примеры запросов
SELECT email, role, is_active FROM users;
SELECT COUNT(*) FROM users WHERE role = 'student';
```

### Использование SQL файлов

Создайте файл `custom-seed.sql`:

```sql
-- Добавление кастомного пользователя
INSERT INTO users (email, password, role, is_active, created_at, updated_at)
VALUES (
    'custom@tpu.ru',
    '$2a$14$hashed_password_here',
    'student',
    true,
    NOW(),
    NOW()
);
```

Выполните:
```bash
docker exec -i postgres-auth psql -U postgres -d auth_db < custom-seed.sql
```

---

## ✅ Проверка данных

### Через API endpoints

```bash
# 1. Получить JWT токен
curl -X POST http://localhost/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@tpu.ru","password":"admin123"}'

# Ответ: {"token":"eyJhbGc...", "user":{...}}

# 2. Проверить subjects
curl http://localhost/api/subjects

# 3. Проверить specializations
curl http://localhost/api/specializations

# 4. Проверить groups
curl http://localhost/api/groups

# 5. Проверить students
curl http://localhost/api/students
```

### Через PostgreSQL

```bash
# Auth users count
docker exec postgres-auth psql -U postgres -d auth_db -c "SELECT COUNT(*) FROM users;"

# Academic subjects count
docker exec postgres-academic psql -U postgres -d academic_db -c "SELECT COUNT(*) FROM subjects;"

# User service students count
docker exec postgres-user psql -U postgres -d user_db -c "SELECT COUNT(*) FROM students;"
```

### Через Web UI

**RabbitMQ Management:**
```
http://localhost:15672
Login: guest / your_password
```

**Traefik Dashboard:**
```
http://localhost:8080
```

---

## 🔄 Пересоздание данных

### Очистка и пересоздание

```bash
# 1. Остановить контейнеры
docker-compose down

# 2. Удалить volumes (УДАЛИТ ВСЕ ДАННЫЕ!)
docker volume rm $(docker volume ls -q | grep roadmap)

# 3. Запустить заново
docker-compose up -d

# 4. Дождаться готовности и заполнить
sleep 30
./seed-docker.sh
```

### Очистка конкретной базы

```bash
# Подключиться к БД
docker exec -it postgres-auth psql -U postgres -d auth_db

# Очистить таблицу
TRUNCATE users RESTART IDENTITY CASCADE;

# Выход
\q

# Заполнить заново
docker exec auth-service sh -c "cd /app/seed && go run ."
```

---

## 🐛 Troubleshooting

### Ошибка: "Failed to connect to database"

**Причина:** БД еще не готова.

**Решение:**
```bash
# Проверить статус
docker-compose ps

# Дождаться healthy статуса
docker-compose logs postgres-auth | grep "ready to accept connections"

# Подождать 30 секунд и повторить
```

### Ошибка: "duplicate key value violates unique constraint"

**Причина:** Данные уже существуют.

**Решение:** Очистите таблицу перед заполнением (см. раздел "Пересоздание данных").

### Ошибка: "permission denied"

**Причина:** Скрипт не исполняемый.

**Решение:**
```bash
chmod +x seed-docker.sh
```

---

## 📝 Примечания

1. **Пароли:** В production используйте более сложные пароли и храните их в `.env` файле.

2. **Идемпотентность:** Seed скрипты очищают данные перед заполнением. Закомментируйте `clearData()` если хотите сохранить существующие данные.

3. **Связи между сервисами:**
   - UUID пользователей из Auth Service должны совпадать с User Service
   - ID специализаций из Academic Service используются в Roadmap Service

4. **Production:** На production сервере выполните seed только один раз после первого деплоя.

5. **Резервные копии:** Перед пересозданием данных сделайте backup:
   ```bash
   docker exec postgres-auth pg_dump -U postgres auth_db > backup_auth.sql
   ```

---

## 🚀 Автоматизация

### Заполнение при деплое (опционально)

Добавьте в `deploy.sh`:

```bash
# После docker-compose up -d
sleep 30
./seed-docker.sh
```

**Внимание:** Используйте только для staging окружения, не для production!

---

## 📚 Дополнительные ресурсы

- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [GORM Documentation](https://gorm.io/docs/)
- [Docker Compose CLI](https://docs.docker.com/compose/reference/)

---

**Последнее обновление:** 2025-12-22
