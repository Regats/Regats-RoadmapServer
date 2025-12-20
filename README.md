# RoadMap Microservices Architecture

Production-ready microservices implementation for the RoadMap system with 5 independent services, API Gateway, and distributed databases.

## Architecture Overview

```
┌──────────────────────────────────────────────────────────┐
│                    Traefik API Gateway                    │
│                       Port: 80                            │
│  - Routing & Load Balancing                              │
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
- JWT token generation/validation
- User registration and login
- Password hashing with bcrypt

### 2. Academic Service (Port 8082)
- Subject management
- Specializations and training directions
- Relation types and qualification levels

### 3. Roadmap Service (Port 8083)
- Roadmap CRUD operations
- Real-time collaboration via WebSocket
- Versioning and publishing

### 4. User Management Service (Port 8084)
- Student management
- Tutor management
- Group management

### 5. Notification Service (Port 8085)
- In-app notifications
- Email notifications
- Event logging

---

## Quick Start

### Prerequisites
- Docker & Docker Compose v2+
- 8GB RAM minimum
- Ports 80, 5433-5437, 6379, 5672, 15672, 8080-8085 available

### Production Deployment

#### Option 1: Automatic CI/CD (Recommended)

1. **Configure GitHub Secrets:**
   - `SERVER_HOST` - your server IP/domain
   - `SERVER_USER` - SSH user
   - `SSH_PRIVATE_KEY` - SSH private key
   - `DEPLOY_PATH` - deployment path (default: /opt/roadmap)

2. **Push to main branch:**
   ```bash
   git add .
   git commit -m "Deploy to production"
   git push origin main
   ```

3. **Monitor deployment:**
   - GitHub Actions will automatically build and deploy
   - Check logs in Actions tab

#### Option 2: Manual Deployment

1. **Clone repository on server:**
   ```bash
   git clone https://github.com/yourusername/your-repo.git /opt/roadmap
   cd /opt/roadmap
   ```

2. **Prepare environment:**
   ```bash
   cp .env.production .env
   # Edit .env with your actual values
   ```

3. **Login to GitHub Container Registry:**
   ```bash
   echo "YOUR_GITHUB_TOKEN" | docker login ghcr.io -u YOUR_USERNAME --password-stdin
   ```

4. **Deploy:**
   ```bash
   chmod +x deploy.sh
   ./deploy.sh
   ```

---

## Configuration

### Environment Variables (.env.production)

The `.env.production` file is tracked in git (private repo). Update it with your production values:

```env
# Database Passwords
AUTH_DB_PASSWORD=strong-password-here
ACADEMIC_DB_PASSWORD=strong-password-here
ROADMAP_DB_PASSWORD=strong-password-here
USER_DB_PASSWORD=strong-password-here
NOTIFICATION_DB_PASSWORD=strong-password-here

# JWT Secret
JWT_SECRET=generate-with-openssl-rand-base64-64

# RabbitMQ
RABBITMQ_USER=admin
RABBITMQ_PASSWORD=strong-password-here

# Docker Registry
REGISTRY=ghcr.io
IMAGE_PREFIX=yourusername/roadmap
TAG=latest

# SMTP (optional)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```

---

## Project Structure

```
microservices/
├── .github/workflows/
│   └── deploy.yml           # CI/CD pipeline
├── auth-service/
│   ├── database/
│   ├── handlers/
│   ├── models/
│   ├── main.go
│   ├── go.mod
│   ├── Dockerfile
│   └── .dockerignore
├── academic-service/        # Same structure
├── roadmap-service/         # Same structure
├── user-service/            # Same structure
├── notification-service/    # Same structure
├── shared/
│   ├── middleware/
│   ├── utils/
│   └── config/
├── api-gateway/
│   ├── traefik.yml
│   └── dynamic.yml
├── docker-compose.yml      # Production deployment
├── deploy.sh               # Deployment script
├── .env.production         # Production env vars (in git)
├── .gitignore
└── README.md
```

---

## Monitoring and Debugging

### Service Health Checks
```bash
# Check all services
curl http://localhost/api/auth/health
curl http://localhost/api/subjects/health
curl http://localhost/api/roadmaps/health
curl http://localhost/api/students/health
curl http://localhost/api/notifications/health
```

### Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f auth-service

# Last 100 lines
docker-compose logs --tail=100 auth-service
```

### Container Stats
```bash
docker stats
```

### Access Databases
```bash
# Auth DB
docker exec -it postgres-auth psql -U postgres -d auth_db

# Academic DB
docker exec -it postgres-academic psql -U postgres -d academic_db
```

---

## API Endpoints

### Auth Service
```
POST   /api/auth/register
POST   /api/auth/login
POST   /api/auth/validate
GET    /api/auth/profile
GET    /health
```

### Academic Service
```
GET    /api/subjects
GET    /api/subjects/:id
POST   /api/subjects
PUT    /api/subjects/:id
DELETE /api/subjects/:id

GET    /api/specializations
POST   /api/specializations
# ... and more

GET    /health
```

### Roadmap Service
```
GET    /api/roadmaps
GET    /api/roadmaps/:id
POST   /api/roadmaps
PUT    /api/roadmaps/:id
DELETE /api/roadmaps/:id
POST   /api/roadmaps/:id/publish
WS     /ws/roadmap/:id

GET    /health
```

### User Service
```
GET    /api/students
GET    /api/students/:uuid
POST   /api/students
PUT    /api/students/:uuid
DELETE /api/students/:uuid

GET    /api/tutors
GET    /api/groups

GET    /health
```

### Notification Service
```
GET    /api/notifications
POST   /api/notifications
POST   /api/notifications/:id/read
POST   /api/notifications/read-all

GET    /api/events
POST   /api/events

POST   /api/email/send
GET    /api/email/logs

GET    /health
```

---

## Troubleshooting

### CI/CD не деплоит

1. **Проверьте GitHub Secrets:**
   - Settings → Secrets → Actions
   - Все обязательные секреты должны быть установлены

2. **Проверьте SSH доступ:**
   ```bash
   ssh -i ~/.ssh/your_key user@your-server
   ```

3. **Проверьте логи в GitHub Actions:**
   - Actions tab → последний workflow

### Сервисы не стартуют

1. **Проверьте .env файл:**
   ```bash
   cat .env
   # Убедитесь что все переменные заполнены
   ```

2. **Проверьте образы:**
   ```bash
   docker images | grep roadmap
   ```

3. **Проверьте логи:**
   ```bash
   docker-compose logs auth-service
   ```

### Порты заняты

```bash
# Windows
netstat -ano | findstr :80

# Linux
netstat -tuln | grep :80
```

---

## Technology Stack

- **Go 1.23** - Backend language
- **Fiber v2** - Web framework
- **GORM** - ORM for PostgreSQL
- **PostgreSQL 16** - Databases
- **Docker & Docker Compose** - Containerization
- **Traefik** - API Gateway
- **Redis** - Caching
- **RabbitMQ** - Message broker
- **GitHub Actions** - CI/CD

---

## License

This microservices architecture is part of the RoadMap project.

**Created:** 2025
**Version:** 1.0.0
