# API Examples and Testing Guide

Complete guide to testing all microservices endpoints.

## Prerequisites

Services must be running:
```bash
docker-compose up -d
```

Or use the starter script:
```bash
./start.bat  # Windows
./start.sh   # Linux/Mac
```

---

## 1. Auth Service (Port 8081)

### Health Check
```bash
curl http://localhost/api/auth/health
```

### Register New User
```bash
curl -X POST http://localhost/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@tpu.ru",
    "password": "admin123",
    "role": "admin"
  }'
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "email": "admin@tpu.ru",
    "role": "admin",
    "is_active": true
  }
}
```

### Login
```bash
curl -X POST http://localhost/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@tpu.ru",
    "password": "admin123"
  }'
```

### Validate Token
```bash
TOKEN="your-jwt-token-here"

curl -X POST http://localhost/api/auth/validate \
  -H "Authorization: Bearer $TOKEN"
```

### Get Profile
```bash
curl http://localhost/api/auth/profile \
  -H "Authorization: Bearer $TOKEN"
```

---

## 2. Academic Service (Port 8082)

### Get All Subjects
```bash
curl http://localhost/api/subjects
```

### Create Subject
```bash
curl -X POST http://localhost/api/subjects \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Advanced Programming"
  }'
```

### Update Subject
```bash
curl -X PUT http://localhost/api/subjects/1 \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "name": "Advanced Programming with Go"
  }'
```

### Get Specializations
```bash
curl http://localhost/api/specializations
```

### Create Specialization
```bash
curl -X POST http://localhost/api/specializations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Software Engineering",
    "training_direction_id": 1
  }'
```

### Get Training Directions
```bash
curl http://localhost/api/training-directions
```

### Create Training Direction
```bash
curl -X POST http://localhost/api/training-directions \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Computer Science",
    "duration": 4,
    "qualification_level_id": 1
  }'
```

### Get Relation Types
```bash
curl http://localhost/api/relation-types
```

### Create Relation Type
```bash
curl -X POST http://localhost/api/relation-types \
  -H "Content-Type: application/json" \
  -d '{
    "code": "B1.BM1",
    "name": "Base Module 1"
  }'
```

---

## 3. Roadmap Service (Port 8083)

### Get All Roadmaps
```bash
curl http://localhost/api/roadmaps
```

### Get Roadmaps by Specialization
```bash
curl "http://localhost/api/roadmaps?specialization_id=29116"
```

### Create Roadmap
```bash
curl -X POST http://localhost/api/roadmaps \
  -H "Content-Type: application/json" \
  -d '{
    "specialization_id": 29116,
    "title": "Software Engineering Learning Path",
    "description": "Complete roadmap for SE students"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "specialization_id": 29116,
    "title": "Software Engineering Learning Path",
    "description": "Complete roadmap for SE students",
    "version": 1,
    "is_published": false
  }
}
```

### Get Roadmap by ID
```bash
curl http://localhost/api/roadmaps/1
```

### Update Roadmap
```bash
curl -X PUT http://localhost/api/roadmaps/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Roadmap Title",
    "description": "Updated description"
  }'
```

### Publish Roadmap
```bash
curl -X POST http://localhost/api/roadmaps/1/publish
```

### Delete Roadmap
```bash
curl -X DELETE http://localhost/api/roadmaps/1
```

### WebSocket Connection (JavaScript)
```javascript
// Connect to roadmap collaboration
const ws = new WebSocket('ws://localhost/ws/roadmap/1');

ws.onopen = () => {
  console.log('Connected to roadmap collaboration');
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Received update:', data);
};

// Send update
ws.send(JSON.stringify({
  type: 'node_added',
  data: {
    subject_id: 42,
    semester: 3,
    credits: 5
  }
}));
```

---

## 4. User Service (Port 8084)

### Get All Students
```bash
curl http://localhost/api/students
```

### Create Student
```bash
# First create base user UUID (normally from Auth Service)
BASE_USER_UUID="550e8400-e29b-41d4-a716-446655440000"

curl -X POST http://localhost/api/students \
  -H "Content-Type: application/json" \
  -d '{
    "base_user_uuid": "'$BASE_USER_UUID'",
    "student_id_number": "12345678",
    "education_type_id": 1,
    "group_id": 1
  }'
```

### Get Student by UUID
```bash
STUDENT_UUID="your-student-uuid"
curl http://localhost/api/students/$STUDENT_UUID
```

### Update Student
```bash
curl -X PUT http://localhost/api/students/$STUDENT_UUID \
  -H "Content-Type: application/json" \
  -d '{
    "student_id_number": "87654321"
  }'
```

### Get All Tutors
```bash
curl http://localhost/api/tutors
```

### Create Tutor
```bash
curl -X POST http://localhost/api/tutors \
  -H "Content-Type: application/json" \
  -d '{
    "base_user_uuid": "'$BASE_USER_UUID'",
    "personal_website_url": "https://example.com/~johndoe"
  }'
```

### Get All Groups
```bash
curl http://localhost/api/groups
```

### Create Group
```bash
curl -X POST http://localhost/api/groups \
  -H "Content-Type: application/json" \
  -d '{
    "name": "8В81",
    "training_direction_id": 1
  }'
```

---

## 5. Notification Service (Port 8085)

### Get All Notifications
```bash
curl http://localhost/api/notifications
```

### Get Notifications for User
```bash
curl "http://localhost/api/notifications?user_id=1"
```

### Get Unread Notifications
```bash
curl "http://localhost/api/notifications?user_id=1&unread_only=true"
```

### Create Notification
```bash
curl -X POST http://localhost/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "type": "roadmap_update",
    "title": "Roadmap Updated",
    "message": "Your roadmap has been updated by the admin"
  }'
```

### Mark Notification as Read
```bash
curl -X POST http://localhost/api/notifications/1/read
```

### Mark All as Read
```bash
curl -X POST "http://localhost/api/notifications/read-all?user_id=1"
```

### Send Email
```bash
curl -X POST http://localhost/api/email/send \
  -H "Content-Type: application/json" \
  -d '{
    "to": "student@tpu.ru",
    "subject": "Roadmap Published",
    "body": "Your learning roadmap has been published!"
  }'
```

### Get Email Logs
```bash
curl http://localhost/api/email/logs
```

### Create Event
```bash
curl -X POST http://localhost/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "roadmap.created",
    "entity_id": 1,
    "user_id": 1,
    "data": "{\"roadmap_id\": 1, \"title\": \"New Roadmap\"}"
  }'
```

### Get Events
```bash
curl http://localhost/api/events
```

### Get Events by Type
```bash
curl "http://localhost/api/events?event_type=roadmap.created"
```

---

## Complete Workflow Example

### 1. Setup and Authentication
```bash
# Register admin user
curl -X POST http://localhost/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@tpu.ru","password":"admin123","role":"admin"}' \
  | jq -r '.token' > token.txt

TOKEN=$(cat token.txt)
echo "Token: $TOKEN"
```

### 2. Create Academic Data
```bash
# Create qualification level
curl -X POST http://localhost/api/qualification-levels \
  -H "Content-Type: application/json" \
  -d '{"name":"Bachelor"}' | jq

# Create training direction
curl -X POST http://localhost/api/training-directions \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Software Engineering",
    "duration":4,
    "qualification_level_id":1
  }' | jq

# Create specialization
curl -X POST http://localhost/api/specializations \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Industrial Software Development",
    "training_direction_id":1
  }' | jq

# Create subjects
curl -X POST http://localhost/api/subjects \
  -H "Content-Type: application/json" \
  -d '{"name":"Programming Fundamentals"}' | jq

curl -X POST http://localhost/api/subjects \
  -H "Content-Type: application/json" \
  -d '{"name":"Data Structures"}' | jq

curl -X POST http://localhost/api/subjects \
  -H "Content-Type: application/json" \
  -d '{"name":"Algorithms"}' | jq
```

### 3. Create Roadmap
```bash
# Create roadmap
curl -X POST http://localhost/api/roadmaps \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "specialization_id":1,
    "title":"SE Bachelor Program",
    "description":"Complete learning path for Software Engineering"
  }' | jq

# Publish roadmap
curl -X POST http://localhost/api/roadmaps/1/publish \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 4. Create User Data
```bash
# Create group
curl -X POST http://localhost/api/groups \
  -H "Content-Type: application/json" \
  -d '{"name":"8В81","training_direction_id":1}' | jq
```

### 5. Send Notification
```bash
# Create notification
curl -X POST http://localhost/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "user_id":1,
    "type":"roadmap_published",
    "title":"Roadmap Published",
    "message":"Your learning roadmap is now available"
  }' | jq

# Send email
curl -X POST http://localhost/api/email/send \
  -H "Content-Type: application/json" \
  -d '{
    "to":"student@tpu.ru",
    "subject":"Roadmap Published",
    "body":"Check out your new learning roadmap!"
  }' | jq
```

---

## Testing with Postman

### Import Collection
1. Open Postman
2. Import > Link
3. Use: `http://localhost/api-docs` (when implemented)

### Environment Variables
```
base_url: http://localhost
token: {{token}}
```

---

## Testing with curl Scripts

### Save this as `test-all.sh`:
```bash
#!/bin/bash

echo "Testing all microservices..."

# Auth Service
echo "1. Testing Auth Service..."
curl -s http://localhost/api/auth/health | jq

# Academic Service
echo "2. Testing Academic Service..."
curl -s http://localhost/api/subjects/health | jq

# Roadmap Service
echo "3. Testing Roadmap Service..."
curl -s http://localhost/api/roadmaps/health | jq

# User Service
echo "4. Testing User Service..."
curl -s http://localhost/api/students/health | jq

# Notification Service
echo "5. Testing Notification Service..."
curl -s http://localhost/api/notifications/health | jq

echo "All tests completed!"
```

Make it executable:
```bash
chmod +x test-all.sh
./test-all.sh
```

---

## Load Testing with k6

### Install k6
```bash
# Windows (Chocolatey)
choco install k6

# Linux
sudo apt-get install k6

# Mac
brew install k6
```

### Load Test Script (`load-test.js`)
```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
  vus: 10,
  duration: '30s',
};

export default function () {
  // Test Auth Service
  let authRes = http.get('http://localhost/api/auth/health');
  check(authRes, { 'auth status is 200': (r) => r.status === 200 });

  // Test Academic Service
  let academicRes = http.get('http://localhost/api/subjects');
  check(academicRes, { 'academic status is 200': (r) => r.status === 200 });

  // Test Roadmap Service
  let roadmapRes = http.get('http://localhost/api/roadmaps');
  check(roadmapRes, { 'roadmap status is 200': (r) => r.status === 200 });

  sleep(1);
}
```

Run:
```bash
k6 run load-test.js
```

---

## Troubleshooting

### Service not responding
```bash
# Check if container is running
docker ps | grep auth-service

# View logs
docker-compose logs -f auth-service

# Restart service
docker-compose restart auth-service
```

### Database connection errors
```bash
# Check database is running
docker ps | grep postgres

# Access database
docker exec -it postgres-auth psql -U postgres -d auth_db
```

### CORS errors
Update `api-gateway/dynamic.yml` and restart Traefik:
```bash
docker-compose restart traefik
```

---

## Next Steps

1. **Add more test data** using the scripts above
2. **Test WebSocket** connections with the roadmap constructor
3. **Monitor** services using Traefik dashboard
4. **Check logs** for any errors

For more examples, see the main README.md file.
