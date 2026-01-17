# db_portfolio Database Schema

Production-ready PostgreSQL database design for Go microservice with sqlc.

## Quick Start

### Prerequisites
- PostgreSQL 15+ (latest stable)
- golang-migrate CLI

### Create Database

```sql
CREATE DATABASE db_portfolio
    WITH ENCODING 'UTF8'
    LC_COLLATE 'en_US.UTF-8'
    LC_CTYPE 'en_US.UTF-8'
    TEMPLATE template0;
```

### Run Migrations

```bash
# Install golang-migrate
brew install golang-migrate  # macOS
# or
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run all migrations
migrate -path db/migrations -database "postgres://user:password@localhost:5432/db_portfolio?sslmode=disable" up

# Rollback last migration
migrate -path db/migrations -database "postgres://user:password@localhost:5432/db_portfolio?sslmode=disable" down 1

# Check current version
migrate -path db/migrations -database "postgres://user:password@localhost:5432/db_portfolio?sslmode=disable" version
```

---

## Entity Relationship Diagram (ERD)

```
┌─────────────────┐
│     users       │
├─────────────────┤
│ id (PK, UUID)   │──────┐
│ email           │      │
│ password_hash   │      │
│ status          │      │
│ ...             │      │
└─────────────────┘      │
         │               │
         │ 1:N           │ 1:N
         ▼               │
┌─────────────────┐      │      ┌─────────────────┐
│  user_sessions  │      │      │   user_skills   │
├─────────────────┤      │      ├─────────────────┤
│ id (PK, UUID)   │      │      │ id (PK, UUID)   │
│ user_id (FK)    │◄─────┘      │ user_id (FK)    │◄───┐
│ refresh_token   │             │ skill_id (FK)   │────┼───┐
│ expires_at      │             │ proficiency     │    │   │
└─────────────────┘             └─────────────────┘    │   │
                                                       │   │
                                                       │   │
┌─────────────────┐      ┌──────────────────┐          │   │
│   experiences   │      │ experience_skills│          │   │
├─────────────────┤      ├──────────────────┤          │   │
│ id (PK, UUID)   │◄────▶│ experience_id(FK)│          │   │
│ company_name    │  M:N │ skill_id (FK)    │──────────┼───┤
│ position        │      └──────────────────┘          │   │
│ start_date      │                                    │   │
└─────────────────┘                                    │   │
                                                       │   │
                                ┌─────────────────┐    │   │
                                │     skills      │◄───┘   │
                                ├─────────────────┤        │
                                │ id (PK, UUID)   │◄───────┘
                                │ name            │
                                │ category        │
                                └─────────────────┘
                                        ▲
                                        │
┌─────────────────┐      ┌──────────────┴───┐
│    projects     │      │  project_skills  │
├─────────────────┤      ├──────────────────┤
│ id (PK, UUID)   │◄────▶│ project_id (FK)  │
│ name            │  M:N │ skill_id (FK)    │
│ slug            │      └──────────────────┘
│ project_url     │
└─────────────────┘

┌─────────────────┐
│   educations    │
├─────────────────┤
│ id (PK, UUID)   │
│ institution     │
│ degree          │
│ field_of_study  │
└─────────────────┘
```

---

## Tables Overview

| Table | Description | Relationships |
|-------|-------------|---------------|
| `users` | Authentication & user accounts | 1:N → user_sessions, user_skills |
| `user_sessions` | JWT refresh token management | N:1 → users |
| `skills` | Master data for technologies/skills | M:N → experiences, projects, users |
| `experiences` | Work history | M:N → skills |
| `experience_skills` | Junction: experience ↔ skills | FK → experiences, skills |
| `educations` | Academic background | Standalone |
| `projects` | Portfolio projects | M:N → skills |
| `project_skills` | Junction: project ↔ skills | FK → projects, skills |
| `user_skills` | User skill proficiency (1-5) | FK → users, skills |

---

## Design Rationale

### Why UUID over SERIAL?

1. **Distributed systems ready** - UUIDs can be generated client-side without DB roundtrip
2. **Security** - Non-sequential IDs prevent enumeration attacks
3. **Merge-friendly** - No collision when merging data from multiple sources
4. **sqlc compatibility** - Maps cleanly to `uuid.UUID` in Go via pgtype
5. **Microservice friendly** - Services can generate IDs independently

### Why Many-to-Many Tables?

1. **Normalization (3NF)** - Eliminates data redundancy
2. **Query flexibility** - Find all skills for a project OR all projects using a skill
3. **Referential integrity** - CASCADE delete maintains consistency
4. **sqlc optimization** - Clean JOIN queries without array manipulation
5. **Future-proof** - Easy to add metadata (e.g., skill importance per project)

### Why Explicit Junction Tables?

```sql
-- Clean sqlc query: Get project with skills
SELECT p.*, s.name as skill_name, s.category
FROM projects p
JOIN project_skills ps ON p.id = ps.project_id
JOIN skills s ON ps.skill_id = s.id
WHERE p.slug = $1;
```

vs. using PostgreSQL arrays (anti-pattern for sqlc):
```sql
-- Harder to query, no referential integrity
SELECT * FROM projects WHERE skill_ids @> ARRAY[$1]::uuid[];
```

### How This Schema Works Well with sqlc

1. **Type safety** - All columns map to Go types
2. **Enum support** - PostgreSQL ENUMs → Go constants
3. **UUID support** - Works with `pgtype.UUID` or `google/uuid`
4. **Nullable handling** - `deleted_at TIMESTAMPTZ` → `pgtype.Timestamptz`
5. **JOIN-friendly** - Normalized schema enables efficient queries

---

## Indexing Strategy

### Primary Indexes (High-Read API)

| Index | Table | Purpose |
|-------|-------|---------|
| `idx_users_email` | users | Login lookup (partial: not deleted) |
| `idx_skills_category` | skills | Filter by category |
| `idx_projects_slug` | projects | Public API lookup |
| `idx_projects_featured` | projects | Homepage featured projects |
| `idx_experiences_dates` | experiences | Timeline sorting |

### Junction Table Indexes

- Both FK columns indexed for bidirectional queries
- Composite unique constraints prevent duplicates

### Partial Indexes

Partial indexes exclude soft-deleted rows for better performance:
```sql
CREATE INDEX idx_users_email ON users (email) WHERE deleted_at IS NULL;
```

---

## Constraints Summary

### Referential Integrity

| Constraint | ON DELETE |
|------------|-----------|
| user_sessions → users | CASCADE |
| experience_skills → experiences | CASCADE |
| experience_skills → skills | CASCADE |
| project_skills → projects | CASCADE |
| project_skills → skills | CASCADE |
| user_skills → users | CASCADE |
| user_skills → skills | CASCADE |

### CHECK Constraints

- `users.email` - Valid email format
- `users.password_hash` - Minimum length (bcrypt: 60 chars)
- `experiences.date_range` - end_date >= start_date
- `user_skills.proficiency` - Range 1-5

---

## Custom Types (ENUMs)

### skill_category
```sql
'frontend' | 'backend' | 'database' | 'devops' | 'tool' | 'language' | 'soft_skill' | 'other'
```

### account_status
```sql
'active' | 'inactive' | 'suspended' | 'pending_verification'
```

---

## Migration Files

```
db/migrations/
├── 000001_init_extensions_enums.up.sql
├── 000001_init_extensions_enums.down.sql
├── 000002_create_users_table.up.sql
├── 000002_create_users_table.down.sql
├── 000003_create_user_sessions_table.up.sql
├── 000003_create_user_sessions_table.down.sql
├── 000004_create_skills_table.up.sql
├── 000004_create_skills_table.down.sql
├── 000005_create_experiences_table.up.sql
├── 000005_create_experiences_table.down.sql
├── 000006_create_experience_skills_table.up.sql
├── 000006_create_experience_skills_table.down.sql
├── 000007_create_educations_table.up.sql
├── 000007_create_educations_table.down.sql
├── 000008_create_projects_table.up.sql
├── 000008_create_projects_table.down.sql
├── 000009_create_project_skills_table.up.sql
├── 000009_create_project_skills_table.down.sql
├── 000010_create_user_skills_table.up.sql
└── 000010_create_user_skills_table.down.sql
```

---

## Performance Considerations

1. **Connection pooling** - Use pgbouncer or built-in pool for high concurrency
2. **Partial indexes** - Exclude soft-deleted rows from indexes
3. **JSONB for images** - Flexible schema without additional table
4. **Timestamp with timezone** - Consistent UTC storage
5. **Trigger-based updated_at** - Automatic audit trail

---

## Future Microservice Expansion

This schema is designed for evolution:

1. **User service** - Extract users, user_sessions, user_skills
2. **Portfolio service** - Extract experiences, educations, projects
3. **Skills service** - Central skill master data (shared)

### Suggested Event Sourcing Points

- User registration → `UserRegistered` event
- Skill creation → `SkillCreated` event  
- Project publish → `ProjectPublished` event

---

## sqlc Configuration Example

```yaml
# sqlc.yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "db/queries/"
    schema: "db/migrations/"
    gen:
      go:
        package: "db"
        out: "internal/db"
        sql_package: "pgx/v5"
        emit_json_tags: true
        emit_prepared_queries: false
        emit_interface: true
        emit_exact_table_names: false
        emit_empty_slices: true
```

---

## Security Notes

1. **Password hashing** - Use bcrypt (cost 12+) or Argon2id
2. **Refresh tokens** - Store SHA-256 hash, not plaintext
3. **Email validation** - CHECK constraint + application-level verification
4. **Soft delete** - Preserve audit trail, comply with data retention
5. **No cascading to skills** - Skills are master data, protected from accidental deletion

---

## License

MIT
