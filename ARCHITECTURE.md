# Microservices Architecture Documentation

## Design Principles

### 1. Domain-Driven Design (DDD)
Each service represents a distinct bounded context:
- **Auth Service:** User authentication domain
- **Academic Service:** Educational content domain
- **Roadmap Service:** Curriculum planning domain
- **User Service:** User management domain
- **Notification Service:** Communication domain

### 2. Database per Service
Each service has its own PostgreSQL database:
- Ensures loose coupling
- Allows independent scaling
- Enables technology diversity
- Isolates failures

### 3. API Gateway Pattern
Traefik serves as the single entry point:
- Centralized routing
- Load balancing
- CORS management
- SSL termination
- Request logging

### 4. Event-Driven Architecture
Services communicate via:
- **Synchronous:** HTTP REST APIs
- **Asynchronous:** RabbitMQ events
- **Real-time:** WebSocket connections

---

## Service Communication

### Synchronous Communication
```
Frontend → API Gateway → Service → Database
```

Example: Get subjects
```
GET /api/subjects → Traefik → Academic Service :8082 → academic_db
```

### Asynchronous Communication
```
Service A → RabbitMQ → Service B
```

Example: Roadmap published event
```
Roadmap Service → roadmap.published event → Notification Service → Email
```

### WebSocket Communication
```
Frontend ←→ WebSocket → Roadmap Service
```

Real-time collaboration on roadmaps.

---

## Data Flow Examples

### User Registration Flow
```
1. POST /api/auth/register
2. Auth Service validates data
3. Hashes password with bcrypt
4. Stores in auth_db
5. Generates JWT token
6. Returns token to client
```

### Get Roadmap Flow
```
1. GET /api/roadmaps/1
2. Traefik routes to Roadmap Service
3. Roadmap Service queries roadmap_db
4. Preloads roadmap nodes
5. Returns JSON response
```

### Create Roadmap with Notification Flow
```
1. POST /api/roadmaps
2. Roadmap Service creates roadmap
3. Publishes "roadmap.created" event to RabbitMQ
4. Notification Service consumes event
5. Creates notification in notification_db
6. Optionally sends email
```

---

## Security Architecture

### Authentication Flow
```
1. User logs in → Auth Service
2. Auth Service generates JWT
3. Client stores JWT
4. Client sends JWT in Authorization header
5. Each service validates JWT (optional middleware)
```

### Authorization
Role-based access control (RBAC):
- **admin:** Full access to all endpoints
- **planner:** Create/edit roadmaps
- **student:** View roadmaps, read-only

### Security Layers
1. **API Gateway:** Rate limiting, IP filtering
2. **Service Level:** JWT validation, role checks
3. **Database Level:** Row-level security (future)

---

## Scalability Strategy

### Horizontal Scaling
```bash
# Scale roadmap service to 3 instances
docker-compose up -d --scale roadmap-service=3
```

Traefik automatically load balances requests.

### Vertical Scaling
Increase container resources:
```yaml
roadmap-service:
  deploy:
    resources:
      limits:
        cpus: '2'
        memory: 2G
```

### Database Scaling
- **Read Replicas:** For read-heavy services
- **Sharding:** For large datasets (future)
- **Connection Pooling:** GORM handles this

---

## Fault Tolerance

### Service Resilience
- Health checks on all services
- Automatic restart on failure
- Circuit breaker pattern (future)

### Database Resilience
- Persistent volumes for data
- Automated backups (setup required)
- Point-in-time recovery

### Message Queue Resilience
- RabbitMQ persistent messages
- Dead letter queues
- Retry mechanisms

---

## Monitoring and Observability

### Health Checks
Every service exposes `/health`:
```json
{
  "status": "ok",
  "service": "auth-service"
}
```

### Logging
- Structured logging with Fiber logger middleware
- Log aggregation (future: ELK stack)
- Correlation IDs for request tracing

### Metrics (Future)
```
Prometheus → Grafana
- Request rate
- Error rate
- Response time
- Database connections
```

---

## Deployment Strategies

### Blue-Green Deployment
```bash
# Deploy new version alongside old
docker-compose -f docker-compose.blue.yml up -d
# Switch traffic in Traefik
# Shutdown old version
docker-compose -f docker-compose.green.yml down
```

### Rolling Updates
```bash
# Update one service at a time
docker-compose up -d --no-deps --build auth-service
```

### Canary Deployment
Route 10% of traffic to new version:
```yaml
# Traefik weighted routing
services:
  auth-service-v1:
    weight: 90
  auth-service-v2:
    weight: 10
```

---

## Technology Choices

### Why Go?
- Fast compilation and execution
- Built-in concurrency (goroutines)
- Small binary size
- Strong standard library
- Excellent for microservices

### Why Fiber?
- Express-like API (familiar)
- Fastest Go web framework
- Built on fasthttp
- Low memory footprint

### Why GORM?
- Feature-rich ORM
- Auto-migration support
- Associations and preloading
- Transaction support

### Why PostgreSQL?
- ACID compliance
- JSONB support (for flexible data)
- Advanced indexing
- Proven reliability

### Why Traefik?
- Dynamic configuration
- Docker integration
- Automatic service discovery
- Built-in Let's Encrypt support

### Why RabbitMQ?
- Message persistence
- Complex routing
- Dead letter queues
- Management UI

---

## Migration from Monolith

### Phase 1: Coexistence (Current)
```
Monolith (TestBackend) + Microservices
```

Both run in parallel. Frontend can use either.

### Phase 2: Strangler Pattern
```
Gradually route traffic from monolith to microservices
```

Example:
```
/api/auth/* → Auth Service
/api/subjects/* → Academic Service
Everything else → Monolith
```

### Phase 3: Complete Migration
```
Decommission monolith
All traffic through microservices
```

---

## API Versioning Strategy

### URL Versioning
```
/api/v1/subjects
/api/v2/subjects
```

### Header Versioning
```
Accept: application/vnd.roadmap.v1+json
```

### Backward Compatibility
- Never break existing endpoints
- Deprecate old versions gradually
- Document breaking changes

---

## Testing Strategy

### Unit Tests
```go
// Test handler
func TestGetSubjects(t *testing.T) {
    app := fiber.New()
    app.Get("/subjects", handlers.GetSubjects)

    req := httptest.NewRequest("GET", "/subjects", nil)
    resp, _ := app.Test(req)

    assert.Equal(t, 200, resp.StatusCode)
}
```

### Integration Tests
Test service-to-service communication:
```bash
# Start test environment
docker-compose -f docker-compose.test.yml up -d

# Run tests
go test ./tests/integration/...
```

### Load Tests
```bash
# k6 load test
k6 run tests/load/subjects.js
```

---

## Cost Optimization

### Development Environment
- Single database with multiple schemas (cheaper)
- Minimal resource allocation
- Local Redis and RabbitMQ

### Production Environment
- Managed databases (RDS, Cloud SQL)
- Auto-scaling based on metrics
- Caching to reduce database load
- CDN for static assets

---

## Future Enhancements

### 1. Service Mesh (Istio/Linkerd)
- Advanced traffic management
- Mutual TLS
- Observability
- Resilience features

### 2. GraphQL Gateway
Replace REST with GraphQL:
```graphql
query {
  roadmap(id: 1) {
    title
    nodes {
      subject {
        name
      }
    }
  }
}
```

### 3. Event Sourcing
Store all state changes as events:
```
roadmap.created
roadmap.node.added
roadmap.published
```

### 4. CQRS
Separate read and write models for better performance.

### 5. Saga Pattern
Handle distributed transactions:
```
CreateRoadmap → AssignSubjects → NotifyUsers → UpdateAnalytics
```

If any step fails, compensating actions rollback changes.

---

## Best Practices

### 1. Keep Services Small
Each service should do one thing well.

### 2. Design for Failure
Assume services will fail. Use:
- Timeouts
- Retries with exponential backoff
- Circuit breakers

### 3. Avoid Distributed Monoliths
Don't create tight coupling between services.

### 4. Use Correlation IDs
Track requests across services:
```
X-Correlation-ID: abc-123-def
```

### 5. Version APIs Early
Even v1 should be versioned.

### 6. Document Everything
- API documentation (Swagger/OpenAPI)
- Architecture diagrams
- Runbooks for operations

---

## Conclusion

This microservices architecture provides:
- **Scalability:** Scale services independently
- **Resilience:** Isolate failures
- **Flexibility:** Use different technologies per service
- **Speed:** Parallel development by teams
- **Maintainability:** Smaller, focused codebases

The architecture is production-ready and follows industry best practices.
