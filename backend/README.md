# Portfolio Backend API

Production-grade Go microservice using PostgreSQL with sqlc (NO ORM).

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         HTTP Request                            │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Gin Router + Middleware                    │
│              (CORS, Logger, Recovery, Auth)                     │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                         Handler Layer                           │
│          (Request validation, DTO mapping, Response)            │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                        UseCase Layer                            │
│            (Business logic, Transaction orchestration)          │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Repository Layer                          │
│              (Wraps sqlc, Domain entity mapping)                │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      sqlc Generated Code                        │
│                    (Type-safe SQL queries)                      │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                         PostgreSQL                              │
└─────────────────────────────────────────────────────────────────┘
```

## Folder Structure

```
backend/
├── cmd/
│   └── api/
│       └── main.go                 # Application entrypoint
├── db/
│   ├── migrations/                 # golang-migrate SQL files
│   └── queries/                    # sqlc query definitions
├── internal/
│   ├── config/                     # Configuration management
│   ├── domain/
│   │   ├── entity/                 # Domain entities
│   │   ├── errors/                 # Domain errors
│   │   └── repository/             # Repository interfaces
│   ├── handler/
│   │   └── http/
│   │       ├── middleware/         # Gin middleware
│   │       ├── auth_handler.go
│   │       ├── project_handler.go
│   │       ├── skill_handler.go
│   │       ├── response.go
│   │       └── router.go
│   ├── infrastructure/
│   │   ├── auth/                   # JWT management
│   │   ├── database/
│   │   │   └── sqlc/               # sqlc generated code
│   │   ├── logger/                 # Zap logger
│   │   └── repository/             # Repository implementations
│   └── usecase/                    # Business logic
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── sqlc.yaml
├── go.mod
└── go.sum
```

## Quick Start

### Prerequisites
- Go 1.23+
- PostgreSQL 16+
- Docker (optional)
- golang-migrate
- sqlc

### Development Setup

```bash
# 1. Copy environment file
cp .env.example .env
# Edit .env with your database credentials

# 2. Start database (using existing mac-postgres container)
make docker-status

# 3. Create database and run migrations
make db-create
make migrate-up

# 4. Generate sqlc code
make sqlc-generate

# 5. Download dependencies
go mod tidy

# 6. Run the application
make run
```

### API Endpoints

#### Public Endpoints
| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/api/v1/projects` | List published projects |
| GET | `/api/v1/projects/featured` | List featured projects |
| GET | `/api/v1/projects/:slug` | Get project by slug |
| GET | `/api/v1/skills` | List all skills |
| GET | `/api/v1/skills/search?q=` | Search skills |

#### Auth Endpoints
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login |
| POST | `/api/v1/auth/refresh` | Refresh access token |
| POST | `/api/v1/auth/logout` | Logout (requires auth) |
| POST | `/api/v1/auth/logout-all` | Logout all sessions |

#### Admin Endpoints (requires auth)
| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/admin/projects` | List all projects |
| POST | `/api/v1/admin/projects` | Create project |
| GET | `/api/v1/admin/projects/:id` | Get project by ID |
| PUT | `/api/v1/admin/projects/:id` | Update project |
| DELETE | `/api/v1/admin/projects/:id` | Delete project |
| POST | `/api/v1/admin/projects/:id/publish` | Publish project |
| POST | `/api/v1/admin/projects/:id/unpublish` | Unpublish project |
| POST | `/api/v1/admin/skills` | Create skill |
| PUT | `/api/v1/admin/skills/:id` | Update skill |
| DELETE | `/api/v1/admin/skills/:id` | Delete skill |

---

## Design Rationale

### Why sqlc Instead of ORM?

| Aspect | sqlc | ORM (GORM) |
|--------|------|------------|
| **Type Safety** | Compile-time SQL validation | Runtime errors |
| **Performance** | Direct SQL, no reflection | Reflection overhead |
| **Debugging** | Clear SQL queries | Magic methods |
| **Learning Curve** | Know SQL = know sqlc | Learn ORM API |
| **N+1 Queries** | Explicit control | Easy to miss |
| **Complex Queries** | Native SQL support | Limited DSL |

**sqlc Benefits:**
1. SQL is the source of truth
2. Generated Go code is type-safe
3. No runtime reflection
4. IDE autocompletion for generated types
5. Easy to optimize queries

### Why Many-to-Many Junction Tables?

```sql
-- Clean normalized structure
projects <---> project_skills <---> skills

-- Benefits:
-- 1. No data duplication
-- 2. Referential integrity with CASCADE
-- 3. Easy to query both directions
-- 4. Can add metadata (e.g., skill importance per project)
```

### Why UUID Over SERIAL?

1. **Distributed Systems**: Generate IDs without DB roundtrip
2. **Security**: Non-sequential, prevents enumeration
3. **Microservices**: No coordination needed between services
4. **Merge-Friendly**: No collision when merging data

### Transaction Pattern with sqlc

```go
func (r *projectRepository) Create(ctx context.Context, params entity.CreateProjectParams) (*entity.Project, error) {
    // Begin transaction
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx)

    // Use transaction-scoped queries
    qtx := r.queries.WithTx(tx)

    // Create project
    project, err := qtx.CreateProject(ctx, ...)
    if err != nil {
        return nil, err
    }

    // Add skills within same transaction
    for _, skillID := range params.SkillIDs {
        _, err := qtx.AddSkillToProject(ctx, ...)
        if err != nil {
            return nil, err
        }
    }

    // Commit only if all operations succeed
    if err := tx.Commit(ctx); err != nil {
        return nil, err
    }

    return project, nil
}
```

### Error Handling Strategy

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│  Domain Error   │     │   Infra Error   │     │  HTTP Response  │
│  (AppError)     │ --> │  (pgx, etc)     │ --> │  (JSON)         │
└─────────────────┘     └─────────────────┘     └─────────────────┘

- Domain errors: Known business errors (NotFound, Validation, etc.)
- Infra errors: Wrapped with context, logged internally
- HTTP response: Clean error structure for clients
```

---

## Best Practices

### 1. Dependency Injection
```go
// All dependencies injected via constructors
func NewAuthUseCase(
    userRepo repository.UserRepository,    // Interface
    sessionRepo repository.SessionRepository,
    jwtManager *auth.JWTManager,
    cfg *config.JWTConfig,
) AuthUseCase
```

### 2. Context Propagation
```go
// Context flows through all layers
func (uc *authUseCase) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
    user, err := uc.userRepo.GetByEmail(ctx, req.Email)  // ctx passed to repo
    // ...
}
```

### 3. Graceful Shutdown
```go
// main.go handles SIGINT/SIGTERM
shutdown := make(chan os.Signal, 1)
signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

select {
case sig := <-shutdown:
    ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
    defer cancel()
    server.Shutdown(ctx)
}
```

### 4. Repository Layer Wrapping sqlc
```go
// Repository wraps sqlc and maps to domain entities
type userRepository struct {
    pool    *pgxpool.Pool
    queries *sqlc.Queries
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
    user, err := r.queries.GetUserByID(ctx, id)  // sqlc call
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, apperrors.NotFound("user")  // domain error
        }
        return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get user", 500)
    }
    return mapUserToDomain(&user), nil  // map to domain entity
}
```

---

## Scaling in Microservice Environment

### Horizontal Scaling
- Stateless API servers behind load balancer
- Database connection pooling with pgbouncer
- Redis for distributed caching (future)

### Service Extraction Path
```
Current: Monolith
├── Auth Module      --> Auth Service (future)
├── Portfolio Module --> Portfolio Service (future)
└── Skills Module    --> Skills Service (shared)
```

### Shared Libraries Pattern
```
/shared/
├── pkg/
│   ├── logger/      # Common logging
│   ├── middleware/  # Common middleware
│   └── errors/      # Common error types
```

---

## Common Pitfalls to Avoid

1. **N+1 Queries**: Always use JOINs or batch queries
2. **Missing Indexes**: Check query plans with EXPLAIN ANALYZE
3. **Transaction Scope**: Keep transactions short
4. **Error Swallowing**: Always wrap and propagate errors
5. **Hardcoded Config**: Use environment variables
6. **Global State**: Inject all dependencies
7. **Missing Context**: Always propagate context.Context

---

## Makefile Commands

```bash
make help           # Show all commands
make run            # Run the application
make build          # Build binary
make test           # Run tests
make docker-status  # Check database container
make db-create      # Create database
make db-drop        # Drop database
make migrate-up     # Run migrations
make migrate-down   # Rollback migration
make sqlc-generate  # Generate sqlc code
make dev-setup      # Full development setup
```

---

## License

MIT
