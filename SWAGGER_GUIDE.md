# 📘 Swagger API Documentation Guide

Руководство по использованию Swagger/OpenAPI документации для RoadMap Microservices API.

## 📄 Файлы документации

- **swagger.yaml** - OpenAPI 3.0 спецификация со всеми endpoints
- Документирует все 5 микросервисов:
  - Auth Service (аутентификация)
  - Academic Service (предметы, специализации)
  - Roadmap Service (роадмапы, WebSocket)
  - User Service (студенты, преподаватели, группы)
  - Notification Service (уведомления, события, email)

---

## 🚀 Просмотр документации

### Вариант 1: Swagger UI в Docker (Рекомендуется)

Запустите Swagger UI как Docker контейнер:

```bash
docker run -d -p 8090:8080 \
  -e SWAGGER_JSON=/swagger/swagger.yaml \
  -v $(pwd)/swagger.yaml:/swagger/swagger.yaml \
  --name swagger-ui \
  swaggerapi/swagger-ui
```

**Windows (PowerShell):**
```powershell
docker run -d -p 8090:8080 `
  -e SWAGGER_JSON=/swagger/swagger.yaml `
  -v ${PWD}/swagger.yaml:/swagger/swagger.yaml `
  --name swagger-ui `
  swaggerapi/swagger-ui
```

Откройте в браузере: **http://localhost:8090**

---

### Вариант 2: Online редактор Swagger

1. Перейдите на https://editor.swagger.io
2. Откройте файл **swagger.yaml**
3. Скопируйте содержимое в редактор
4. Swagger Editor автоматически отобразит документацию

---

### Вариант 3: VS Code расширение

1. Установите расширение: **Swagger Viewer** или **OpenAPI (Swagger) Editor**
2. Откройте `swagger.yaml` в VS Code
3. Нажмите `Shift + Alt + P` → "Preview Swagger"

---

### Вариант 4: Redoc (альтернативный UI)

```bash
docker run -d -p 8091:80 \
  -e SPEC_URL=/swagger/swagger.yaml \
  -v $(pwd)/swagger.yaml:/usr/share/nginx/html/swagger/swagger.yaml \
  --name redoc \
  redocly/redoc
```

Откройте: **http://localhost:8091**

---

## 🔐 Аутентификация в Swagger UI

Большинство endpoints требуют JWT токен. Вот как его получить:

### Шаг 1: Получите JWT токен

**Через Swagger UI:**
1. Найдите endpoint `POST /api/auth/login`
2. Нажмите "Try it out"
3. Введите credentials:
   ```json
   {
     "email": "admin@tpu.ru",
     "password": "admin123"
   }
   ```
4. Нажмите "Execute"
5. Скопируйте `token` из ответа

**Через curl:**
```bash
curl -X POST http://localhost/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@tpu.ru","password":"admin123"}'
```

Ответ:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {...}
}
```

### Шаг 2: Авторизуйтесь в Swagger UI

1. Нажмите кнопку **"Authorize"** (замок) вверху страницы
2. Вставьте токен в поле "Value":
   ```
   Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
   ```
   (Обязательно добавьте "Bearer " перед токеном!)
3. Нажмите "Authorize"
4. Теперь все защищенные endpoints будут включать этот токен автоматически

---

## 📖 Структура документации

### Теги (категории endpoints)

- **Authentication** - Регистрация, логин, валидация токена
- **Subjects** - CRUD операции с предметами
- **Specializations** - Управление специализациями
- **Training Directions** - Направления подготовки
- **Relation Types** - Типы связей предмет-специализация
- **Roadmaps** - Создание и управление роадмапами
- **WebSocket** - Real-time collaboration
- **Students** - Управление студентами
- **Tutors** - Управление преподавателями
- **Groups** - Учебные группы
- **Notifications** - Уведомления пользователей
- **Events** - Логирование событий
- **Email** - Отправка email
- **Health** - Проверка здоровья сервисов

### Для каждого endpoint указано:

- **HTTP метод** (GET, POST, PUT, DELETE)
- **URL path** с параметрами
- **Request body** схема (для POST/PUT)
- **Response** схемы для всех статус-кодов
- **Примеры** запросов и ответов
- **Требуется ли аутентификация**

---

## 🧪 Тестирование API через Swagger UI

### Пример: Создание нового предмета

1. Убедитесь что вы авторизованы (см. раздел "Аутентификация")
2. Найдите `POST /api/subjects`
3. Нажмите "Try it out"
4. Измените Request Body:
   ```json
   {
     "name": "Kubernetes для разработчиков"
   }
   ```
5. Нажмите "Execute"
6. Проверьте Response:
   - Status 201 = успех
   - В теле ответа будет созданный объект с `id`

### Пример: Получение списка студентов

1. Найдите `GET /api/students`
2. Нажмите "Try it out"
3. Нажмите "Execute"
4. Получите массив студентов с preloaded данными (BaseUser, Group)

### Пример: WebSocket подключение

WebSocket нельзя тестировать через Swagger UI. Используйте:

**JavaScript:**
```javascript
const ws = new WebSocket('ws://localhost/ws/roadmap/1');

ws.onopen = () => {
  console.log('Connected to roadmap 1');
  ws.send(JSON.stringify({ action: 'subscribe' }));
};

ws.onmessage = (event) => {
  console.log('Received:', event.data);
};
```

**Инструменты:**
- [WebSocket King Client](https://chrome.google.com/webstore/detail/websocket-king-client/cbcbkhdmedgianpaifchdaddpnmgnknn)
- [Postman](https://www.postman.com/) (поддерживает WebSocket)
- [wscat](https://github.com/websockets/wscat) (CLI):
  ```bash
  npx wscat -c ws://localhost/ws/roadmap/1
  ```

---

## 📝 Примеры использования

### 1. Полный цикл работы с роадмапом

```bash
# 1. Логин
TOKEN=$(curl -s -X POST http://localhost/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@tpu.ru","password":"admin123"}' | jq -r '.token')

# 2. Создать роадмап
ROADMAP_ID=$(curl -s -X POST http://localhost/api/roadmaps \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "specialization_id": 1,
    "title": "DevOps Engineer 2024",
    "description": "Complete DevOps learning path"
  }' | jq -r '.id')

# 3. Получить роадмап с нодами
curl -X GET http://localhost/api/roadmaps/$ROADMAP_ID \
  -H "Authorization: Bearer $TOKEN"

# 4. Опубликовать роадмап
curl -X POST http://localhost/api/roadmaps/$ROADMAP_ID/publish \
  -H "Authorization: Bearer $TOKEN"
```

### 2. Работа со студентами

```bash
# Получить всех студентов
curl http://localhost/api/students

# Получить конкретного студента по UUID
curl http://localhost/api/students/550e8400-e29b-41d4-a716-446655440000

# Создать студента (требует токен)
curl -X POST http://localhost/api/students \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "base_user_uuid": "550e8400-e29b-41d4-a716-446655440001",
    "student_id_number": "STU-2024-099",
    "education_type_id": 1,
    "group_id": 1
  }'
```

### 3. Уведомления

```bash
# Создать уведомление
curl -X POST http://localhost/api/notifications \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "type": "info",
    "title": "Новый роадмап",
    "message": "Доступен роадмап DevOps Engineer 2024",
    "metadata": "{\"roadmap_id\": 5}"
  }'

# Получить непрочитанные уведомления
curl "http://localhost/api/notifications?user_id=1&unread_only=true"

# Отметить как прочитанное
curl -X POST http://localhost/api/notifications/1/read \
  -H "Authorization: Bearer $TOKEN"
```

---

## 🔍 Поиск и фильтрация

### Фильтрация роадмапов по специализации

```bash
GET /api/roadmaps?specialization_id=1
```

В Swagger UI:
1. `GET /api/roadmaps`
2. "Try it out"
3. Заполните query параметр `specialization_id`
4. Execute

### Фильтрация уведомлений

```bash
# Только непрочитанные
GET /api/notifications?user_id=1&unread_only=true

# Все уведомления пользователя
GET /api/notifications?user_id=1
```

### Фильтрация событий

```bash
# По типу события
GET /api/events?event_type=roadmap.created

# По пользователю
GET /api/events?user_id=1
```

---

## 🛠️ Генерация клиентского кода

Swagger позволяет генерировать клиенты на разных языках.

### Online Generator

1. Откройте https://editor.swagger.io
2. Вставьте `swagger.yaml`
3. Меню: **Generate Client** → выберите язык
   - JavaScript
   - TypeScript (axios/fetch)
   - Python
   - Java
   - C#
   - Go
   - и другие

### Swagger Codegen CLI

```bash
# Установка
npm install -g @openapitools/openapi-generator-cli

# Генерация TypeScript Axios клиента
openapi-generator-cli generate \
  -i swagger.yaml \
  -g typescript-axios \
  -o ./generated-client

# Генерация Python клиента
openapi-generator-cli generate \
  -i swagger.yaml \
  -g python \
  -o ./python-client
```

---

## 📚 Схемы данных (Models)

Все модели данных описаны в секции `components/schemas`:

### Основные модели

- **User** - Пользователь (Auth Service)
- **Subject** - Предмет
- **Specialization** - Специализация
- **TrainingDirection** - Направление подготовки
- **Roadmap** - Роадмап
- **RoadmapNode** - Нода роадмапа (JSONB)
- **Student** - Студент (с UUID)
- **Tutor** - Преподаватель (с UUID)
- **Group** - Учебная группа
- **Notification** - Уведомление
- **Event** - Событие
- **EmailLog** - Лог отправки email

### Request/Response модели

- **LoginRequest** / **RegisterRequest**
- **TokenResponse** (JWT + User)
- **ErrorResponse** (стандартный формат ошибки)
- **HealthResponse** (статус сервиса)

Каждая модель включает:
- Типы полей
- Обязательность полей
- Валидация (min/max length, format)
- Примеры значений

---

## 🧩 Интеграция с фронтенд проектами

### React + TypeScript + Axios

```typescript
// Генерируем клиент
openapi-generator-cli generate -i swagger.yaml -g typescript-axios -o ./src/api

// Используем в компонентах
import { AuthenticationApi, Configuration } from './api';

const authApi = new AuthenticationApi(
  new Configuration({ basePath: 'http://localhost' })
);

// Логин
const { data } = await authApi.loginUser({
  email: 'admin@tpu.ru',
  password: 'admin123'
});

localStorage.setItem('token', data.token);

// Используем токен
const config = new Configuration({
  basePath: 'http://localhost',
  accessToken: localStorage.getItem('token') || ''
});

const roadmapApi = new RoadmapsApi(config);
const roadmaps = await roadmapApi.getAllRoadmaps();
```

### Vue 3 + Fetch API

```typescript
import type { LoginRequest, TokenResponse } from './types';

const API_BASE = 'http://localhost';

export async function login(credentials: LoginRequest): Promise<TokenResponse> {
  const response = await fetch(`${API_BASE}/api/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(credentials)
  });

  if (!response.ok) throw new Error('Login failed');
  return response.json();
}
```

---

## 📊 Статистика API

- **Всего endpoints:** 60+
- **Сервисов:** 5
- **Моделей данных:** 25+
- **HTTP методы:** GET, POST, PUT, DELETE
- **Аутентификация:** JWT Bearer Token
- **Форматы ответов:** JSON
- **Поддержка WebSocket:** Да (для Roadmap Service)

---

## 🐛 Troubleshooting

### Swagger UI не загружается

**Проблема:** Контейнер не запускается или порт занят.

**Решение:**
```bash
# Проверить запущенные контейнеры
docker ps

# Проверить логи
docker logs swagger-ui

# Использовать другой порт
docker run -d -p 8888:8080 ... swagger-ui
```

### Ошибка CORS при запросах из Swagger UI

**Проблема:** Traefik блокирует CORS запросы.

**Решение:** Убедитесь что Traefik правильно настроен в `api-gateway/dynamic.yml`:

```yaml
middlewares:
  cors-headers:
    headers:
      accessControlAllowOriginList:
        - "http://localhost:8090"  # Добавьте порт Swagger UI
```

### 401 Unauthorized при защищенных endpoints

**Проблема:** Токен не передается или истек.

**Решение:**
1. Получите новый токен через `/api/auth/login`
2. В Swagger UI нажмите "Authorize"
3. Вставьте: `Bearer <your-token>`
4. Проверьте что токен не истек (lifetime = 24 часа)

### Не работает WebSocket endpoint

**Проблема:** Swagger UI не поддерживает WebSocket.

**Решение:** Используйте специализированные инструменты:
- Postman (WebSocket request)
- wscat CLI: `npx wscat -c ws://localhost/ws/roadmap/1`
- Browser JavaScript: `new WebSocket('ws://localhost/ws/roadmap/1')`

---

## 📖 Дополнительные ресурсы

- [OpenAPI 3.0 Specification](https://swagger.io/specification/)
- [Swagger UI Documentation](https://swagger.io/tools/swagger-ui/)
- [Swagger Editor](https://editor.swagger.io/)
- [OpenAPI Generator](https://openapi-generator.tech/)
- [Redoc Alternative Viewer](https://redocly.com/)

---

**Автор:** RoadMap Microservices Team
**Версия API:** 1.0.0
**Последнее обновление:** 2025-12-22
