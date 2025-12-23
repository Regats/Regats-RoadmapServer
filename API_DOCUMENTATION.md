# API Documentation - RoadMap System

## Базовая информация

**Base URL:** `http://localhost:8080/api`

**Формат данных:** JSON

**Авторизация:** JWT Bearer Token

## Содержание

1. [Аутентификация](#аутентификация)
2. [Пользователи](#пользователи)
3. [Направления подготовки](#направления-подготовки)
4. [Специализации](#специализации)
5. [Предметы](#предметы)
6. [Roadmaps](#roadmaps)
7. [Группы](#группы)
8. [Преподаватели](#преподаватели)

---

## Аутентификация

### POST /api/auth/login
Вход в систему

**Request:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response (200 OK):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refreshToken": "refresh_token_here",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "firstName": "Иван",
    "lastName": "Иванов",
    "role": "student"
  },
  "expiresIn": 3600
}
```

**Errors:**
- `400` - Неверные учетные данные
- `401` - Пользователь не найден или заблокирован

---

### POST /api/auth/refresh
Обновление access token

**Request:**
```json
{
  "refreshToken": "refresh_token_here"
}
```

**Response (200 OK):**
```json
{
  "token": "new_access_token",
  "expiresIn": 3600
}
```

---

### POST /api/auth/logout
Выход из системы (инвалидация токенов)

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "Successfully logged out"
}
```

---

### POST /api/auth/register
Регистрация нового пользователя (только для админов)

**Headers:**
```
Authorization: Bearer <admin_token>
```

**Request:**
```json
{
  "email": "newuser@example.com",
  "password": "password123",
  "firstName": "Петр",
  "lastName": "Петров",
  "middleName": "Петрович",
  "role": "student"
}
```

**Response (201 Created):**
```json
{
  "id": 123,
  "email": "newuser@example.com",
  "firstName": "Петр",
  "lastName": "Петров",
  "role": "student"
}
```

---

## Пользователи

### GET /api/users/me
Получить информацию о текущем пользователе

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": 1,
  "email": "user@example.com",
  "firstName": "Иван",
  "lastName": "Иванов",
  "middleName": "Иванович",
  "role": "student",
  "group": {
    "id": 101,
    "name": "8К81",
    "specializationId": 29116
  },
  "permissions": ["view_roadmaps", "export_roadmaps"]
}
```

---

### GET /api/users/:id
Получить информацию о пользователе по ID (только admin/planner)

**Headers:**
```
Authorization: Bearer <admin_token>
```

**Response (200 OK):**
```json
{
  "id": 123,
  "email": "user@example.com",
  "firstName": "Иван",
  "lastName": "Иванов",
  "middleName": "Иванович",
  "role": "student",
  "createdAt": "2024-01-15T10:30:00Z",
  "updatedAt": "2024-01-15T10:30:00Z"
}
```

---

### PUT /api/users/:id
Обновить информацию пользователя

**Headers:**
```
Authorization: Bearer <token>
```

**Request:**
```json
{
  "firstName": "Иван",
  "lastName": "Иванов",
  "email": "newemail@example.com"
}
```

**Response (200 OK):**
```json
{
  "id": 1,
  "email": "newemail@example.com",
  "firstName": "Иван",
  "lastName": "Иванов",
  "updatedAt": "2024-12-18T15:30:00Z"
}
```

---

## Направления подготовки

### GET /api/training-directions
Получить список всех направлений подготовки

**Query Parameters:**
- `qualification_level_id` (optional) - Фильтр по уровню квалификации

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "Программная инженерия",
    "code": "09.03.04",
    "duration": 8,
    "qualificationLevel": {
      "id": 1,
      "name": "Бакалавриат"
    },
    "specializationsCount": 2
  },
  {
    "id": 2,
    "name": "Прикладная информатика",
    "code": "09.03.03",
    "duration": 8,
    "qualificationLevel": {
      "id": 1,
      "name": "Бакалавриат"
    },
    "specializationsCount": 3
  }
]
```

---

### GET /api/training-directions/:id
Получить направление подготовки по ID

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "Программная инженерия",
  "code": "09.03.04",
  "duration": 8,
  "qualificationLevel": {
    "id": 1,
    "name": "Бакалавриат"
  },
  "specializations": [
    {
      "id": 29116,
      "name": "Промышленная разработка программного обеспечения"
    },
    {
      "id": 29113,
      "name": "Информационные технологии и интеллектуальный анализ данных"
    }
  ]
}
```

---

## Специализации

### GET /api/specializations
Получить список специализаций

**Query Parameters:**
- `training_direction_id` (optional) - Фильтр по направлению подготовки

**Response (200 OK):**
```json
[
  {
    "id": 29116,
    "name": "Промышленная разработка программного обеспечения",
    "trainingDirection": {
      "id": 1,
      "name": "Программная инженерия",
      "code": "09.03.04"
    },
    "hasRoadmap": true
  },
  {
    "id": 29113,
    "name": "Информационные технологии и интеллектуальный анализ данных",
    "trainingDirection": {
      "id": 1,
      "name": "Программная инженерия",
      "code": "09.03.04"
    },
    "hasRoadmap": true
  }
]
```

---

### GET /api/specializations/:id
Получить специализацию по ID

**Response (200 OK):**
```json
{
  "id": 29116,
  "name": "Промышленная разработка программного обеспечения",
  "trainingDirection": {
    "id": 1,
    "name": "Программная инженерия",
    "code": "09.03.04",
    "duration": 8
  },
  "subjects": [
    {
      "id": 1,
      "name": "История России",
      "semester": 1,
      "credits": 2,
      "relationType": {
        "code": "Б1.БМ1",
        "name": "Базовая часть. Модуль базовой инженерной подготовки"
      }
    }
  ]
}
```

---

## Предметы

### GET /api/subjects
Получить список предметов

**Query Parameters:**
- `specialization_id` (optional) - Фильтр по специализации
- `semester` (optional) - Фильтр по семестру
- `relation_type_id` (optional) - Фильтр по типу отношения

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "История России",
    "credits": 2,
    "semester": 1
  },
  {
    "id": 2,
    "name": "Основы российской государственности",
    "credits": 2,
    "semester": 1
  }
]
```

---

### GET /api/subjects/:id
Получить предмет по ID

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "История России",
  "specializations": [
    {
      "specializationId": 29116,
      "semester": 1,
      "credits": 2,
      "relationType": "Б1.БМ1"
    },
    {
      "specializationId": 29113,
      "semester": 1,
      "credits": 2,
      "relationType": "Б1.БМ1"
    }
  ],
  "tutors": [
    {
      "id": 10,
      "firstName": "Иван",
      "lastName": "Петров",
      "middleName": "Сергеевич"
    }
  ]
}
```

---

## Roadmaps

### GET /api/roadmaps/:specializationId
Получить roadmap для специализации

**Response (200 OK):**
```json
{
  "roadmapId": 1,
  "specializationId": 29116,
  "parts": [
    {
      "id": "node_1",
      "type": "subject",
      "position": { "x": 100, "y": 100 },
      "data": {
        "label": "История России",
        "subjectId": 1,
        "semester": 1,
        "credits": 2,
        "relationType": "Б1.БМ1",
        "expanded": false
      },
      "style": {
        "width": 172,
        "height": 68
      }
    },
    {
      "id": "node_2",
      "type": "subject",
      "position": { "x": 300, "y": 100 },
      "data": {
        "label": "Математика 1.3",
        "subjectId": 6,
        "semester": 1,
        "credits": 8,
        "relationType": "Б1.БМ1",
        "expanded": false
      }
    }
  ],
  "edges": [
    {
      "id": "edge_1_2",
      "source": "node_1",
      "target": "node_2",
      "type": "smoothstep",
      "markerEnd": {
        "type": "arrowclosed"
      }
    }
  ]
}
```

**Errors:**
- `404` - Roadmap не найден для указанной специализации

---

### PUT /api/roadmaps/:specializationId
Создать или обновить roadmap (только planner/admin)

**Headers:**
```
Authorization: Bearer <planner_or_admin_token>
```

**Request:**
```json
{
  "parts": [
    {
      "id": "node_1",
      "type": "subject",
      "position": { "x": 100, "y": 100 },
      "data": {
        "label": "История России",
        "subjectId": 1,
        "semester": 1,
        "credits": 2
      }
    }
  ],
  "edges": [
    {
      "id": "edge_1_2",
      "source": "node_1",
      "target": "node_2"
    }
  ]
}
```

**Response (200 OK):**
```json
{
  "message": "Roadmap saved successfully",
  "roadmapId": 1,
  "nodesCount": 45,
  "edgesCount": 52
}
```

**Errors:**
- `403` - Недостаточно прав
- `400` - Невалидные данные
- `404` - Специализация не найдена

---

### DELETE /api/roadmaps/:specializationId
Удалить roadmap (только admin)

**Headers:**
```
Authorization: Bearer <admin_token>
```

**Response (200 OK):**
```json
{
  "message": "Roadmap deleted successfully"
}
```

---

### GET /api/roadmaps/:specializationId/export
Экспортировать roadmap (возвращает JSON для генерации PDF/PNG на клиенте)

**Response (200 OK):**
```json
{
  "specializationId": 29116,
  "specializationName": "Промышленная разработка программного обеспечения",
  "data": { ... },
  "metadata": {
    "exportedAt": "2024-12-18T15:30:00Z",
    "exportedBy": {
      "id": 1,
      "name": "Иван Иванов"
    }
  }
}
```

---

## Группы

### GET /api/groups
Получить список групп

**Query Parameters:**
- `specialization_id` (optional) - Фильтр по специализации
- `year` (optional) - Фильтр по году поступления

**Response (200 OK):**
```json
[
  {
    "id": 101,
    "name": "8К81",
    "specializationId": 29116,
    "studentsCount": 25,
    "year": 2020
  },
  {
    "id": 102,
    "name": "8К82",
    "specializationId": 29116,
    "studentsCount": 23,
    "year": 2020
  }
]
```

---

### GET /api/groups/:id
Получить группу по ID

**Response (200 OK):**
```json
{
  "id": 101,
  "name": "8К81",
  "year": 2020,
  "specialization": {
    "id": 29116,
    "name": "Промышленная разработка программного обеспечения",
    "trainingDirection": {
      "name": "Программная инженерия",
      "code": "09.03.04"
    }
  },
  "students": [
    {
      "id": 1001,
      "firstName": "Иван",
      "lastName": "Иванов",
      "middleName": "Иванович",
      "email": "student1@example.com"
    }
  ],
  "studentsCount": 25
}
```

---

## Преподаватели

### GET /api/tutors
Получить список преподавателей

**Query Parameters:**
- `department_id` (optional) - Фильтр по кафедре
- `subject_id` (optional) - Фильтр по предмету

**Response (200 OK):**
```json
[
  {
    "id": 10,
    "firstName": "Иван",
    "lastName": "Петров",
    "middleName": "Сергеевич",
    "email": "tutor@example.com",
    "departments": [
      {
        "id": 1,
        "name": "Кафедра программной инженерии"
      }
    ],
    "subjectsCount": 3
  }
]
```

---

### GET /api/tutors/:id
Получить преподавателя по ID

**Response (200 OK):**
```json
{
  "id": 10,
  "firstName": "Иван",
  "lastName": "Петров",
  "middleName": "Сергеевич",
  "email": "tutor@example.com",
  "departments": [
    {
      "id": 1,
      "name": "Кафедра программной инженерии",
      "school": {
        "id": 1,
        "name": "Инженерная школа информационных технологий и робототехники"
      }
    }
  ],
  "subjects": [
    {
      "id": 1,
      "name": "История России"
    },
    {
      "id": 30,
      "name": "Алгоритмы и структуры данных"
    }
  ]
}
```

---

## Дополнительные эндпоинты

### GET /api/relation-types
Получить типы отношений (Б1.БМ1, Б1.ВМ2, и т.д.)

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "code": "Б1.БМ1",
    "name": "Базовая часть. Модуль базовой инженерной подготовки"
  },
  {
    "id": 2,
    "code": "Б1.БМ2",
    "name": "Базовая часть. Модуль направления подготовки"
  }
]
```

---

### GET /api/qualification-levels
Получить уровни квалификации

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "Бакалавриат"
  },
  {
    "id": 2,
    "name": "Магистратура"
  },
  {
    "id": 3,
    "name": "Специалитет"
  }
]
```

---

## Коды ошибок

| Код | Описание |
|-----|----------|
| 200 | OK - Успешный запрос |
| 201 | Created - Ресурс создан |
| 204 | No Content - Успешно, нет содержимого |
| 400 | Bad Request - Неверный запрос |
| 401 | Unauthorized - Требуется авторизация |
| 403 | Forbidden - Доступ запрещен |
| 404 | Not Found - Ресурс не найден |
| 409 | Conflict - Конфликт (например, email уже существует) |
| 422 | Unprocessable Entity - Невалидные данные |
| 500 | Internal Server Error - Внутренняя ошибка сервера |

## Формат ошибок

```json
{
  "error": "Описание ошибки",
  "code": "ERROR_CODE",
  "details": {
    "field": "Дополнительная информация"
  }
}
```

## Примеры использования

### JavaScript (Fetch API)

```javascript
// Логин
const login = async (email, password) => {
  const response = await fetch('http://localhost:8080/api/auth/login', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ email, password }),
  });

  const data = await response.json();
  localStorage.setItem('token', data.token);
  return data.user;
};

// Получить roadmap
const getRoadmap = async (specializationId) => {
  const token = localStorage.getItem('token');
  const response = await fetch(`http://localhost:8080/api/roadmaps/${specializationId}`, {
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  return await response.json();
};

// Сохранить roadmap
const saveRoadmap = async (specializationId, data) => {
  const token = localStorage.getItem('token');
  const response = await fetch(`http://localhost:8080/api/roadmaps/${specializationId}`, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${token}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });

  return await response.json();
};
```

### React Service Example

```javascript
// services/api.js
const API_BASE_URL = 'http://localhost:8080/api';

class ApiService {
  async request(endpoint, options = {}) {
    const token = localStorage.getItem('token');
    const headers = {
      'Content-Type': 'application/json',
      ...options.headers,
    };

    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const response = await fetch(`${API_BASE_URL}${endpoint}`, {
      ...options,
      headers,
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error);
    }

    return await response.json();
  }

  // Auth
  login(email, password) {
    return this.request('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
  }

  // Roadmaps
  getRoadmap(specializationId) {
    return this.request(`/roadmaps/${specializationId}`);
  }

  saveRoadmap(specializationId, data) {
    return this.request(`/roadmaps/${specializationId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  // Training Directions
  getTrainingDirections() {
    return this.request('/training-directions');
  }
}

export default new ApiService();
```

## WebSocket (Будущая функциональность)

Для real-time обновлений roadmap при одновременном редактировании можно добавить WebSocket:

```
ws://localhost:8080/ws/roadmap/:specializationId
```

**События:**
- `roadmap:update` - Roadmap обновлен
- `user:joined` - Пользователь присоединился к редактированию
- `user:left` - Пользователь покинул редактирование
- `node:moved` - Узел перемещен
- `edge:created` - Связь создана

Это можно реализовать позже для collaborative editing.
