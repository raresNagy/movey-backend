# Software Engineering: System and Database Design in Movey

**Author:** Rares Nagy  
**Course:** Fontys University of Applied Sciences  
**Date:** November 2025

## Overview

This document outlines the software engineering methodologies and design decisions implemented in the Movey event management application. The project demonstrates systematic application of software engineering principles including system architecture design, database modeling, API design, and development workflow management.

## System Architecture

### Architectural Pattern: Layered Architecture

The Movey application follows a **layered architecture** pattern that separates concerns into distinct layers:

```
+-------------------------------------+
|           Presentation Layer        |
|        (Templ Components)           |
+-------------------------------------+
|            Handler Layer            |
|        (HTTP Handlers & API)        |
+-------------------------------------+
|           Business Logic            |
|      (Authentication & Sessions)    |
+-------------------------------------+
|            Data Layer               |
|         (Database Queries)          |
+-------------------------------------+
|          Infrastructure             |
|      (PostgreSQL Database)         |
+-------------------------------------+
```

### Layer Responsibilities

**Presentation Layer:**

- User interface components using Templ templating
- Client-side interactions with HTMX
- Progressive enhancement with minimal JavaScript

**Handler Layer:**

- HTTP request routing and response handling
- Input validation and sanitization
- Session management and authentication checks

**Business Logic Layer:**

- User authentication and authorization
- Event management operations
- Security implementations (password hashing, session tokens)

**Data Layer:**

- Type-safe database queries using sqlc
- Database connection pooling with pgxpool
- Transaction management and data integrity

**Infrastructure Layer:**

- PostgreSQL database with proper schema design
- Docker containerization for deployment
- Environment configuration management

## Database Design

### Entity Relationship Modeling

The database schema was designed using **Entity Relationship Diagram (ERD)** methodology to ensure proper data modeling and relationship management.

#### Core Entities

**Users Entity:**

```sql
CREATE TABLE public.users (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL UNIQUE,
  name character varying NOT NULL,
  email character varying NOT NULL UNIQUE,
  password character varying NOT NULL,
  created_at timestamp without time zone DEFAULT now(),
  CONSTRAINT users_pkey PRIMARY KEY (id)
);
```

**Events Entity:**

```sql
CREATE TABLE public.events (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL UNIQUE,
  name character varying NOT NULL,
  description text DEFAULT ''::text,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  start_date timestamptz,
  creator_id bigint REFERENCES users(id) ON DELETE SET NULL,
  CONSTRAINT events_pkey PRIMARY KEY (id),
  CONSTRAINT events_creator_id_fkey FOREIGN KEY (creator_id) REFERENCES public.users(id)
);
```

**Sessions Entity:**

```sql
CREATE TABLE public.sessions (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  token TEXT UNIQUE NOT NULL,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL
);
```

**Event Attendees Entity (Junction Table):**

```sql
CREATE TABLE public.event_atendees (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  antendee_id bigint NOT NULL,
  event_id bigint NOT NULL,
  joined_at timestamp with time zone DEFAULT now(),
  CONSTRAINT event_atendees_pkey PRIMARY KEY (id),
  CONSTRAINT event_atendees_antendee_id_fkey FOREIGN KEY (antendee_id) REFERENCES public.users(id),
  CONSTRAINT event_atendees_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id) ON DELETE CASCADE
);
```

### Entity Relationship Diagram Analysis

The ERD design follows these principles:

**Primary Entities:**

- **Users**: Central entity for authentication and identification
- **Events**: Core business entity representing event information
- **Sessions**: Security entity for user session management

**Relationship Types:**

- **Users -> Events**: One-to-Many (creator relationship)
- **Users <-> Events**: Many-to-Many (attendance relationship via junction table)
- **Users -> Sessions**: One-to-Many (session management)

**Key Design Decisions:**

1. **Creator Relationship**: Events have a creator_id with ON DELETE SET NULL to preserve event data even if creator account is deleted

2. **Attendance Tracking**: Junction table `event_atendees` enables many-to-many relationship between users and events with timestamps

3. **Session Management**: Separate sessions table with CASCADE deletion ensures cleanup when users are deleted

4. **Data Integrity**: Foreign key constraints maintain referential integrity across all relationships

### Database Normalization

The schema achieves **Third Normal Form (3NF)**:

**First Normal Form (1NF):**

- All tables have atomic values
- Each record is unique with primary keys
- No repeating groups or arrays

**Second Normal Form (2NF):**

- Eliminates partial dependencies
- Non-key attributes depend on entire primary key
- Junction table properly separates attendance data

**Third Normal Form (3NF):**

- Eliminates transitive dependencies
- Non-key attributes depend only on primary key
- Creator information normalized through foreign key reference

### Query Optimization Strategy

**Type-Safe Query Generation with sqlc:**

```sql
-- name: GetEventCreator :one
SELECT u.name
FROM users u
JOIN events e ON e.creator_id = u.id
WHERE e.id = $1;

-- name: CountEventAttendees :one
SELECT COUNT(*) FROM event_atendees
WHERE event_id = $1;

-- name: IsUserAttendingEvent :one
SELECT EXISTS(
    SELECT 1 FROM event_atendees
    WHERE antendee_id = $1 AND event_id = $2
);
```

**Query Design Benefits:**

- **Compile-time validation**: sqlc generates type-safe Go code
- **Performance optimization**: Indexed foreign keys for fast joins
- **Parameterized queries**: Automatic SQL injection prevention

## API Design

### RESTful API Architecture

The application implements RESTful principles with clear resource-based URLs:

**User Management:**

- `POST /api/new-user` - User registration
- `POST /api/check-login` - User authentication
- `POST /api/logout` - Session termination

**Event Management:**

- `GET /api/events` - List all events
- `POST /api/new-event` - Create new event
- `POST /api/events/{id}/join` - Join specific event
- `GET /api/events/{id}/creator` - Get event creator
- `GET /api/events/{id}/participants/count` - Get participant count

### API Response Design

**Consistent Error Handling:**

```go
// Generic error responses prevent information leakage
http.Redirect(w, r, "/login?error=Invalid+email+or+password", http.StatusSeeOther)
```

**HTMX-Optimized Responses:**

```go
// HTML fragments for dynamic updates
w.Header().Set("Content-Type", "text/html")
fmt.Fprintf(w, "%d participants", count)
```

### Connection Pool Management

**Database Connection Strategy:**

```go
// Connection pooling for concurrent request handling
pool, err := pgxpool.New(context.Background(), databaseURL)
if err != nil {
    log.Fatal("Failed to create connection pool:", err)
}
```

**Benefits of Connection Pooling:**

- **Concurrent request handling**: Multiple simultaneous database operations
- **Resource optimization**: Reused connections reduce overhead
- **Error resilience**: Pool management handles connection failures

## Software Development Lifecycle

### Version Control Strategy

**Git Workflow:**

- **Feature branching**: Isolated development of new features
- **Commit conventions**: Clear, descriptive commit messages
- **Code review process**: Systematic evaluation before merging

### Development Environment

**Docker-based Development:**

```yaml
services:
  app:
    build: .
    ports:
      - "8080:8080"
    depends_on:
      - db
  db:
    image: postgres:15
    environment:
      POSTGRES_DB: movey
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
```

**Benefits:**

- **Environment consistency**: Identical development and production environments
- **Dependency isolation**: Containerized services prevent conflicts
- **Easy deployment**: Production-ready container configuration

### Code Generation and Build Process

**Automated Code Generation:**

```bash
# Template compilation
templ generate

# SQL code generation
sqlc generate

# Application build
go build -v -o app ./cmd/server/
```

**Build Pipeline Benefits:**

- **Type safety**: Compile-time validation of templates and queries
- **Performance**: Pre-compiled templates and optimized queries
- **Developer experience**: Automatic code generation reduces boilerplate

## Testing Strategy

### Database Testing

**Test Data Management:**

- **Schema validation**: Automated testing of database constraints
- **Migration testing**: Verification of schema changes
- **Query performance**: Benchmarking of complex queries

### Integration Testing

**API Endpoint Testing:**

- **Authentication flow**: Complete user registration and login process
- **Event lifecycle**: Creation, joining, and participant management
- **Error handling**: Validation of error responses and edge cases

## Security Engineering

### Authentication Architecture

**Session-based Authentication:**

- **Secure token generation**: UUID v4 with cryptographic randomness
- **Server-side validation**: Session tokens stored and validated server-side
- **Automatic expiration**: Time-based session invalidation

### Data Protection

**Password Security:**

- **Argon2ID hashing**: Memory-hard function resistant to attacks
- **Salt generation**: Unique salts prevent rainbow table attacks
- **Timing attack prevention**: Constant-time comparison functions

**Input Validation:**

- **Server-side validation**: All user inputs validated before processing
- **SQL injection prevention**: Parameterized queries via sqlc
- **XSS protection**: Server-side template rendering with proper escaping

## Performance Engineering

### Database Performance

**Indexing Strategy:**

- **Primary key indexes**: Automatic indexing on ID columns
- **Foreign key indexes**: Optimized join performance
- **Unique constraints**: Email uniqueness with index optimization

### Application Performance

**Efficient Resource Handling:**

- **Connection pooling**: Optimal database connection management
- **Static asset serving**: Direct Go HTTP server for CSS/JS
- **Template compilation**: Pre-compiled templates for fast rendering

### Scalability Considerations

**Horizontal Scaling Preparation:**

- **Stateless application design**: Session data stored in database
- **Database connection pooling**: Ready for multiple application instances
- **Container orchestration**: Docker-ready for Kubernetes deployment

## Deployment Engineering

### Containerization Strategy

**Multi-stage Docker Build:**

```dockerfile
FROM golang:1.25
WORKDIR /usr/src/app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -v -o /usr/local/bin/app ./cmd/server/
CMD ["/usr/local/bin/app"]
```

**Production Considerations:**

- **Minimal attack surface**: Single binary deployment
- **Environment configuration**: External configuration management
- **Health checks**: Application monitoring and alerting preparation

## Conclusion

The Movey application demonstrates comprehensive software engineering practices:

**System Design:**

- **Layered architecture** provides clear separation of concerns
- **RESTful API design** ensures maintainable and scalable interfaces
- **Connection pooling** enables concurrent request handling

**Database Engineering:**

- **Entity Relationship Diagram** methodology ensures proper data modeling
- **Normalization to 3NF** eliminates data redundancy and anomalies
- **Type-safe queries** provide compile-time validation and performance optimization

**Development Process:**

- **Automated code generation** reduces errors and improves productivity
- **Docker containerization** ensures environment consistency
- **Comprehensive testing strategy** validates functionality and performance

**Security and Performance:**

- **Defense-in-depth** security architecture protects user data
- **Performance optimization** through connection pooling and efficient queries
- **Scalability preparation** for future growth requirements

The implementation showcases understanding of modern software engineering principles while maintaining code quality, security, and performance standards suitable for production deployment. The systematic approach to design, development, and deployment demonstrates professional software engineering practices applicable to enterprise-level applications.
