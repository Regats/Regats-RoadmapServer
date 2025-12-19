# RoadMap Microservices Architecture

Complete microservices implementation for the RoadMap system with 5 independent services, API Gateway, and distributed databases.

> **⚠️ IMPORTANT:** Before running anything, execute `init-modules.bat` (Windows) or `./init-modules.sh` (Linux/Mac) to initialize Go modules and fix import errors!

## 📚 Documentation

- **[INDEX.md](INDEX.md)** - 📑 Complete documentation index
- **[QUICKSTART.md](QUICKSTART.md)** - ⚡ Get started in 3 minutes
- **[ARCHITECTURE.md](ARCHITECTURE.md)** - 🏗️ Architecture deep dive
- **[API_EXAMPLES.md](API_EXAMPLES.md)** - 📝 API usage examples
- **[TROUBLESHOOTING.md](TROUBLESHOOTING.md)** - 🔧 Fix common issues
- **[SOLUTION_SUMMARY.md](SOLUTION_SUMMARY.md)** - 💡 Import problem solution

## Architecture Overview

```
┌──────────────────────────────────────────────────────────┐
│                    Traefik API Gateway                    │
│                       Port: 80                            │
│  - Routing & Load Balancing                              │
│  - JWT Validation                                        │
│  - CORS Management                                       │
└────────────────────┬─────────────────────────────────────┘
                     │
     ┌───────────────┼───────────────┬──────────────┬──────────────┐
     │               │               │              │              │
     ▼               ▼               ▼              ▼              ▼
┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐
│Auth      │  │Academic  │  │Roadmap   │  │User      │  │Notif.    │
│Service   │  │Service   │  │Service   │  │Service   │  │Service   │
│:8081     │  │:8082     │  │:8083     │  │:8084     │  │:8085     │
└────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘
     │            │              │             │             │
     ▼            ▼              ▼             ▼             ▼
┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
│PostgreSQL│ │PostgreSQL│ │PostgreSQL│ │PostgreSQL│ │PostgreSQL│
│auth_db   │ │academic_ │ │roadmap_  │ │user_db   │ │notif_db  │
│:5433     │ │db :5434  │ │db :5435  │ │:5436     │ │:5437     │
└──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘

Infrastructure:
┌──────────────┐  ┌──────────────┐
│Redis Cache   │  │RabbitMQ      │
│:6379         │  │:5672, :15672 │
└──────────────┘  └──────────────┘
```

## Services

### 1. Auth Service (Port 8081)
**Responsibility:** Authentication and authorization

**Features:**
- JWT token generation/validation
- User registration and login
- Password hashing with bcrypt
- Token-based authentication

**API Endpoints:**
```
POST   /api/auth/register     - Register new user
POST   /api/auth/login        - Login user
POST   /api/auth/validate     - Validate JWT token
GET    /api/auth/profile      - Get user profile
GET    /health                - Health check
```

**Database:** `auth_db` (PostgreSQL on port 5433)

---

### 2. Academic Service (Port 8082)
**Responsibility:** Academic data management

**Features:**
- Subject management
- Specializations and training directions
- Relation types and qualification levels
- Educational programs

**API Endpoints:**
```
# Subjects
GET    /api/subjects          - Get all subjects
GET    /api/subjects/:id      - Get subject by ID
POST   /api/subjects          - Create subject
PUT    /api/subjects/:id      - Update subject
DELETE /api/subjects/:id      - Delete subject

# Specializations
GET    /api/specializations
GET    /api/specializations/:id
POST   /api/specializations
PUT    /api/specializations/:id
DELETE /api/specializations/:id

# Training Directions
GET    /api/training-directions
GET    /api/training-directions/:id
POST   /api/training-directions
PUT    /api/training-directions/:id
DELETE /api/training-directions/:id

# Relation Types
GET    /api/relation-types
GET    /api/relation-types/:id
POST   /api/relation-types

GET    /health
```

**Database:** `academic_db` (PostgreSQL on port 5434)

---

### 3. Roadmap Service (Port 8083)
**Responsibility:** Roadmap creation and collaboration

**Features:**
- Roadmap CRUD operations
- Real-time collaboration via WebSocket
- Versioning support
- Publishing workflow

**API Endpoints:**
```
GET    /api/roadmaps                  - Get all roadmaps
GET    /api/roadmaps/:id              - Get roadmap by ID
POST   /api/roadmaps                  - Create roadmap
PUT    /api/roadmaps/:id              - Update roadmap
DELETE /api/roadmaps/:id              - Delete roadmap
POST   /api/roadmaps/:id/publish      - Publish roadmap

# WebSocket
WS     /ws/roadmap/:id                - Real-time collaboration

GET    /health
```

**Database:** `roadmap_db` (PostgreSQL on port 5435)

---

### 4. User Management Service (Port 8084)
**Responsibility:** User data management

**Features:**
- Student management
- Tutor management
- Group management
- Department and school hierarchy

**API Endpoints:**
```
# Students
GET    /api/students
GET    /api/students/:uuid
POST   /api/students
PUT    /api/students/:uuid
DELETE /api/students/:uuid

# Tutors
GET    /api/tutors
GET    /api/tutors/:uuid
POST   /api/tutors
PUT    /api/tutors/:uuid
DELETE /api/tutors/:uuid

# Groups
GET    /api/groups
GET    /api/groups/:id
POST   /api/groups
PUT    /api/groups/:id
DELETE /api/groups/:id

GET    /health
```

**Database:** `user_db` (PostgreSQL on port 5436)

---

### 5. Notification Service (Port 8085)
**Responsibility:** Notifications and event tracking

**Features:**
- In-app notifications
- Email notifications (simulated)
- Event logging
- Read/unread tracking

**API Endpoints:**
```
# Notifications
GET    /api/notifications             - Get notifications
GET    /api/notifications/:id         - Get notification
POST   /api/notifications             - Create notification
POST   /api/notifications/:id/read    - Mark as read
POST   /api/notifications/read-all    - Mark all as read
DELETE /api/notifications/:id         - Delete notification

# Events
GET    /api/events                    - Get events
POST   /api/events                    - Create event

# Email
POST   /api/email/send                - Send email
GET    /api/email/logs                - Get email logs

GET    /health
```

**Database:** `notification_db` (PostgreSQL on port 5437)

---

## Quick Start

### Prerequisites
- Docker Desktop installed
- Docker Compose v2+
- Go 1.23+ (for local development)
- 8GB RAM minimum
- Ports 80, 5433-5437, 6379, 5672, 15672 available

### 1. Clone and Navigate
```bash
cd "D:\Project-RoadMap\Server Go\microservices"
```

### 2. Initialize Go Modules ⚠️ IMPORTANT
Before building or running services, initialize Go modules:

**Windows:**
```bash
init-modules.bat
```

**Linux/Mac:**
```bash
chmod +x init-modules.sh
./init-modules.sh
```

This script will:
- Download all Go dependencies
- Create `go.sum` files
- Verify module integrity
- Fix import errors

### 3. Create Environment Files
Each service needs a `.env` file. Copy from examples:

```bash
# Auth Service
cp auth-service/.env.example auth-service/.env

# Academic Service
cp academic-service/.env.example academic-service/.env

# Roadmap Service
cp roadmap-service/.env.example roadmap-service/.env

# User Service
cp user-service/.env.example user-service/.env

# Notification Service
cp notification-service/.env.example notification-service/.env
```

### 4. Start All Services
```bash
docker-compose up -d
```

This will start:
- 5 microservices
- 5 PostgreSQL databases
- Traefik API Gateway
- Redis cache
- RabbitMQ message broker

### 5. Verify Services
```bash
# Check all containers are running
docker-compose ps

# Check service health
curl http://localhost/api/auth/health
curl http://localhost/api/subjects/health
curl http://localhost/api/roadmaps/health
curl http://localhost/api/students/health
curl http://localhost/api/notifications/health
```

### 6. Access Services

**API Gateway (Traefik Dashboard):**
```
http://localhost:8080/dashboard/
```

**Direct Service Access:**
- Auth Service: `http://localhost/api/auth/*`
- Academic Service: `http://localhost/api/subjects/*`
- Roadmap Service: `http://localhost/api/roadmaps/*`
- User Service: `http://localhost/api/students/*`
- Notification Service: `http://localhost/api/notifications/*`

**Infrastructure:**
- RabbitMQ Management: `http://localhost:15672` (guest/guest)
- Redis: `localhost:6379`

---

## Development

### Running Individual Services Locally

#### 1. Auth Service
```bash
cd auth-service
cp .env.example .env
# Edit .env with local database settings
go mod download
go run main.go
```

#### 2. Academic Service
```bash
cd academic-service
cp .env.example .env
go mod download
go run main.go
```

Same pattern for other services.

### Building Services
```bash
# Build all services
docker-compose build

# Build specific service
docker-compose build auth-service

# Rebuild without cache
docker-compose build --no-cache
```

### Viewing Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f auth-service
docker-compose logs -f roadmap-service

# Last 100 lines
docker-compose logs --tail=100 academic-service
```

---

## API Usage Examples

### 1. Register and Login
```bash
# Register new user
curl -X POST http://localhost/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "password123",
    "role": "admin"
  }'

# Login
curl -X POST http://localhost/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "password123"
  }'
```

### 2. Get Academic Data
```bash
# Get all subjects
curl http://localhost/api/subjects

# Get specializations
curl http://localhost/api/specializations

# Get training directions
curl http://localhost/api/training-directions
```

### 3. Create Roadmap
```bash
# Create new roadmap
curl -X POST http://localhost/api/roadmaps \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "specialization_id": 29116,
    "title": "Software Engineering Roadmap",
    "description": "Complete learning path"
  }'
```

### 4. WebSocket Connection
```javascript
// Connect to roadmap collaboration
const ws = new WebSocket('ws://localhost/ws/roadmap/1');

ws.onopen = () => {
  console.log('Connected to roadmap');
};

ws.onmessage = (event) => {
  console.log('Received update:', event.data);
};

ws.send(JSON.stringify({
  type: 'update',
  data: { /* roadmap changes */ }
}));
```

---

## Database Management

### Access Databases
```bash
# Auth DB
docker exec -it postgres-auth psql -U postgres -d auth_db

# Academic DB
docker exec -it postgres-academic psql -U postgres -d academic_db

# Roadmap DB
docker exec -it postgres-roadmap psql -U postgres -d roadmap_db

# User DB
docker exec -it postgres-user psql -U postgres -d user_db

# Notification DB
docker exec -it postgres-notification psql -U postgres -d notification_db
```

### Database Migrations
Migrations run automatically on service startup via GORM AutoMigrate.

To manually trigger:
```bash
docker-compose restart auth-service
docker-compose logs -f auth-service
```

---

## Monitoring and Debugging

### Service Health Checks
```bash
# Check all services
for port in 8081 8082 8083 8084 8085; do
  echo "Service on $port:"
  curl http://localhost:$port/health
  echo ""
done
```

### Container Stats
```bash
# Real-time stats
docker stats

# Specific service
docker stats auth-service
```

### Debugging Issues
```bash
# Restart specific service
docker-compose restart auth-service

# View detailed logs
docker-compose logs --tail=200 -f auth-service

# Execute commands in container
docker exec -it auth-service sh

# Inspect container
docker inspect auth-service
```

---

## Production Deployment

### Environment Variables
Update `.env` files with production values:

```env
# Auth Service
DB_HOST=production-postgres-host
DB_PASSWORD=strong-password-here
JWT_SECRET=generate-random-secret-key
```

### Security Checklist
- [ ] Change all default passwords
- [ ] Generate new JWT secret
- [ ] Enable SSL/TLS on API Gateway
- [ ] Configure firewall rules
- [ ] Set up database backups
- [ ] Enable rate limiting
- [ ] Add API authentication
- [ ] Configure logging aggregation
- [ ] Set up monitoring (Prometheus/Grafana)

### Scaling Services
```bash
# Scale specific service
docker-compose up -d --scale roadmap-service=3

# Update Traefik to load balance
# It will automatically detect new instances
```

---

## Troubleshooting

### Common Issues

#### 1. Port Already in Use
```bash
# Check what's using the port
netstat -ano | findstr :80
netstat -ano | findstr :5432

# Kill the process or change port in docker-compose.yml
```

#### 2. Services Not Connecting to Database
```bash
# Check database is running
docker-compose ps | grep postgres

# Check database logs
docker-compose logs postgres-auth

# Restart database
docker-compose restart postgres-auth
```

#### 3. CORS Errors
Update `api-gateway/dynamic.yml` with your frontend URL:
```yaml
accessControlAllowOriginList:
  - "http://your-frontend-url.com"
```

Then restart Traefik:
```bash
docker-compose restart traefik
```

---

## Project Structure

```
microservices/
├── auth-service/
│   ├── database/
│   ├── handlers/
│   ├── models/
│   ├── main.go
│   ├── go.mod
│   ├── Dockerfile
│   └── .env.example
├── academic-service/
│   └── ... (same structure)
├── roadmap-service/
│   └── ... (same structure)
├── user-service/
│   └── ... (same structure)
├── notification-service/
│   └── ... (same structure)
├── shared/
│   ├── middleware/
│   ├── utils/
│   └── config/
├── api-gateway/
│   ├── traefik.yml
│   └── dynamic.yml
├── docker-compose.yml
└── README.md
```

---

## Technology Stack

**Backend:**
- Go 1.23
- Fiber v2 (Web framework)
- GORM (ORM)
- PostgreSQL 16
- JWT authentication
- WebSocket support

**Infrastructure:**
- Docker & Docker Compose
- Traefik (API Gateway)
- Redis (Caching)
- RabbitMQ (Message broker)

---

## Next Steps

1. **Integrate with Existing Frontend:**
   - Update `roadmapdesigner.client` to use `http://localhost/api/*`
   - Update `roadmap-constructor` to use WebSocket endpoint

2. **Add More Features:**
   - Implement email sending in Notification Service
   - Add rate limiting per user
   - Implement API key authentication
   - Add request/response logging

3. **Monitoring:**
   - Set up Prometheus metrics
   - Add Grafana dashboards
   - Configure alerting

4. **Testing:**
   - Add unit tests for each service
   - Integration tests
   - Load testing with k6

---

## Support

For issues or questions:
- Check logs: `docker-compose logs -f <service-name>`
- Verify health: `curl http://localhost/api/<service>/health`
- Restart service: `docker-compose restart <service-name>`

---

## License

This microservices architecture is part of the RoadMap project.

**Created:** 2025
**Version:** 1.0.0
