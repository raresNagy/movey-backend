# Movey Application - Design Document

**Author:** Rares Nagy  
**Course:** Fontys University of Applied Sciences  
**Date:** November 2025  
**Version:** 1.0

## Table of Contents

1. [Introduction](#introduction)
2. [System Architecture](#system-architecture)
3. [Database Design](#database-design)
4. [API Design](#api-design)
5. [User Interface Design](#user-interface-design)
6. [Security Design](#security-design)
7. [Deployment Architecture](#deployment-architecture)

## Introduction

### Purpose

This design document describes the architecture, components, and technical decisions for the Movey event management application. It serves as a reference for understanding the system's structure, data flow, and interaction patterns.

### Scope

Movey is a web-based application that enables users to:

- Register and authenticate securely
- Create and manage events
- Browse available events
- Join events and track participation
- View real-time participant counts

### Design Goals

- **Security First**: Implement industry-standard security practices for user data protection
- **Scalability**: Design for concurrent users with efficient database connection pooling
- **User Experience**: Provide responsive, interactive interface with real-time updates
- **Maintainability**: Use clean architecture with separation of concerns
- **Performance**: Optimize database queries and minimize client-server roundtrips

## System Architecture

### Architectural Pattern

Movey implements a **layered architecture** with clear separation between presentation, application logic, and data access layers.

```
+---------------------------------------------------------+
|                    Client (Browser)                     |
|                  HTML + CSS + HTMX                      |
+---------------------------------------------------------+
                          <-> HTTP
+---------------------------------------------------------+
|                  Presentation Layer                     |
|              Templ Components (Go Templates)            |
+---------------------------------------------------------+
|                    Handler Layer                        |
|        HTTP Routing, Request/Response Processing        |
+---------------------------------------------------------+
|                  Business Logic Layer                   |
|          Authentication, Authorization, Sessions        |
+---------------------------------------------------------+
|                    Data Access Layer                    |
|              sqlc Generated Queries (pgxpool)           |
+---------------------------------------------------------+
|                   Database Layer                        |
|                    PostgreSQL 15                        |
+---------------------------------------------------------+
```

### Technology Stack

**Backend:**

- **Language**: Go 1.25
- **Web Framework**: Standard library `net/http`
- **Database Driver**: pgx/pgxpool v5 (PostgreSQL driver with connection pooling)
- **Query Builder**: sqlc (type-safe SQL code generation)
- **Template Engine**: Templ (type-safe HTML templating)

**Frontend:**

- **HTML**: Semantic HTML5
- **CSS**: Custom CSS with design token system
- **JavaScript**: Minimal vanilla JS + HTMX for dynamic interactions
- **HTTP Library**: HTMX 2.0.7 (for AJAX requests and DOM updates)

**Database:**

- **DBMS**: PostgreSQL 15
- **Connection Management**: pgxpool for connection pooling

**Infrastructure:**

- **Containerization**: Docker
- **Orchestration**: Docker Compose
- **Version Control**: Git

### Component Interaction Flow

```
User Request → HTTP Handler → Authentication Check → Business Logic
                                                            ↓
                                                    Data Access Layer
                                                            ↓
                                                        Database
                                                            ↓
                                                    Response Generation
                                                            ↓
                                                    Templ Component
                                                            ↓
                                                    HTML Response → User
```

## Database Design

### Entity Relationship Diagram

The database schema follows a normalized design (3NF) with clear entity relationships:

**[INSERT ERD DIAGRAM HERE]**

_Note: The ERD should be exported and placed here showing the relationships between Users, Events, Sessions, and Event_Attendees tables._

### Database Schema

#### Users Table

Stores user account information with secure password hashes.

**Purpose:** Maintains all registered user accounts in the system.

**Fields:**

- `id`: Unique identifier (automatically assigned, incrementing number)
- `name`: Username for display throughout the application
- `email`: Unique email address used for login (must be unique across all users)
- `password`: Securely hashed password using Argon2ID algorithm
- `created_at`: Timestamp recording when the account was created

**Constraints:**

- Each user has a unique ID number
- Email addresses cannot be duplicated (enforced by database)
- All fields are required (cannot be empty)

#### Events Table

Stores event information with creator tracking.

**Purpose:** Contains all events created by users in the system.

**Fields:**

- `id`: Unique event identifier (automatically assigned)
- `name`: Event title or name
- `description`: Detailed event information (optional field)
- `created_at`: Timestamp recording when the event was created
- `start_date`: Scheduled date and time when the event will occur
- `creator_id`: References the user who created this event

**Relationships:**

- Each event is created by one user (Many Events -> One User)
- If the creator's account is deleted, the event remains but creator information is removed
- Events can have multiple attendees (handled through Event_Attendees table)

#### Sessions Table

Manages user authentication sessions.

**Purpose:** Tracks active user login sessions for security and authentication.

**Fields:**

- `id`: Unique session identifier (automatically assigned)
- `token`: Randomly generated unique session token (UUID format)
- `user_id`: References the user who owns this session
- `created_at`: Timestamp recording when the session was created
- `expires_at`: Timestamp indicating when the session will expire (30 days from creation)

**Relationships:**

- Each session belongs to one user (Many Sessions -> One User)
- When a user account is deleted, all their sessions are automatically removed
- Sessions are validated on each request to protected pages

#### Event_Attendees Table (Junction Table)

Tracks many-to-many relationship between users and events.

**Purpose:** Records which users have joined which events, enabling the many-to-many relationship.

**Fields:**

- `id`: Unique attendance record identifier (automatically assigned)
- `attendee_id`: References the user who is attending
- `event_id`: References the event being attended
- `joined_at`: Timestamp recording when the user joined the event

**Relationships:**

- Links users to events they're attending (Many Users <-> Many Events)
- One user can attend multiple events
- One event can have multiple attendees
- When an event is deleted, all attendance records for that event are automatically removed
- This creates the connection between users and events for participation tracking

### Data Integrity

**Foreign Key Constraints:**

- Enforce referential integrity between tables
- Cascade deletions for dependent data (sessions, attendances)
- Preserve events when creator is deleted (SET NULL)

**Unique Constraints:**

- User emails must be unique
- Session tokens must be unique
- User IDs and Event IDs are unique

**Not Null Constraints:**

- Essential fields (names, emails, passwords) cannot be null
- Foreign keys for active relationships are required

## API Design

### Endpoint Table

| HTTP Method | Endpoint                              | Description                             | Authentication Required |
| ----------- | ------------------------------------- | --------------------------------------- | ----------------------- |
| POST        | `/api/new-user`                       | Register a new user account             | No                      |
| POST        | `/api/check-login`                    | Authenticate user and create session    | No                      |
| POST        | `/api/logout`                         | Terminate user session                  | Yes                     |
| GET         | `/api/users`                          | List all users (admin/debug)            | No                      |
| POST        | `/api/new-event`                      | Create a new event                      | Yes                     |
| GET         | `/api/events`                         | List all events                         | No                      |
| POST        | `/api/events/{id}/join`               | Join an event                           | Yes                     |
| GET         | `/api/events/{id}/creator`            | Get event creator name                  | No                      |
| GET         | `/api/events/{id}/participants/count` | Get current participant count for event | No                      |

### Page Routes

| HTTP Method | Endpoint        | Description            | Authentication Required     |
| ----------- | --------------- | ---------------------- | --------------------------- |
| GET         | `/`             | Landing page / home    | No                          |
| GET         | `/signup`       | User registration form | No (redirects if logged in) |
| GET         | `/login`        | User login form        | No (redirects if logged in) |
| GET         | `/feed`         | Event listing page     | Yes                         |
| GET         | `/create-event` | Event creation form    | Yes                         |

### API Response Formats

**Structured Data Responses:**
Used for data endpoints like user lists and event lists. Returns organized information in JSON format containing user IDs, names, and email addresses.

**HTML Fragment Responses:**
Used for dynamic page updates. Returns small pieces of HTML that replace specific parts of the page, such as updating a "Join Event" button to show "Joined (checkmark)" after the user joins.

**Text Responses:**
Used for simple data display like participant counts. Returns plain text such as "5 participants".

**Redirects:**
Used after form submissions to navigate users to appropriate pages, potentially including error or success messages in the URL.

## User Interface Design

### Design System

**Color Palette:**

The application uses a nature-inspired color scheme with green tones:

- **Primary Color**: Deep forest green (#31572c) - Used for main backgrounds
- **Secondary Color**: Dark forest green (#132a13) - Used for navigation and headers
- **Accent Color**: Light yellow-green (#ecf39e) - Used for highlights and interactive elements
- **Background Color**: Matches primary for consistency
- **Foreground Color**: Medium green (#90a955) - Used for content containers and cards

**Typography:**

- Primary Font: "Kanit" (modern sans-serif font from Google Fonts)
- Font Sizes: Responsive sizing that adapts to different screen sizes
- Line Heights: 1.5 times the font size for comfortable reading

### Component Structure

**Base Layout:**

- Fixed navigation header
- Responsive main content area
- Consistent footer

**Navigation Component:**

- Dynamic content based on authentication state
- Logged out: Login, Sign Up links
- Logged in: Create Event, Logout buttons

**Event Card Component:**

- Collapsible/expandable content
- Title bar with event name, author, participant count
- Action buttons (Join, Read more)
- Real-time updates via HTMX

**Form Components:**

- Consistent styling across all forms
- Error message display
- Input validation feedback
- Submit buttons with loading states

### Responsive Design

**Breakpoints:**

- Mobile: < 768px
- Tablet: 768px - 1024px
- Desktop: > 1024px

**Layout Strategy:**

- Fluid widths with max-width constraints
- Flexible grid for event cards
- Stack navigation on mobile

## Security Design

### Authentication Flow

When a user attempts to log in, the following process occurs:

1. User enters their email and password in the login form
2. Server checks that the email follows valid email format rules
3. Server searches the database for a user account with that email address
4. Server compares the entered password against the stored password hash using Argon2ID algorithm
5. If passwords match, server generates a unique random session token (UUID format)
6. Server saves this session token in the database linked to the user's account
7. Server sends a secure cookie to the user's browser containing the session token
8. Server redirects the user to the event feed page

This process ensures that passwords are never stored or transmitted in plain text.

### Password Security

**Hashing Algorithm:** Argon2ID (industry-standard password hashing)

The application uses Argon2ID with the following security parameters:

- Memory Usage: 64 MiB (makes attacks computationally expensive)
- Iterations: 3 passes through the algorithm
- Parallelism: Uses 2 parallel threads
- Salt: 16 bytes of random data (unique for each password)
- Output: 32 bytes of hash data

**How Password Storage Works:**

Each password is transformed into a long string of characters that includes:

- The algorithm version and parameters
- A unique random "salt" value
- The resulting password hash

This makes it virtually impossible to reverse-engineer the original password from the stored data.

### Session Management

**Session Tokens:**

After successful login, the system creates session tokens with these characteristics:

- Generated using UUID v4 format (ensures each token is unique and unpredictable)
- Stored in the database on the server side (not just in the browser)
- Expires automatically after 30 days
- Validated every time the user accesses a protected page

**Cookie Security Configuration:**

When the session token is sent to the user's browser, it's configured with multiple security settings:

- **Name**: "session-token" (identifier for the cookie)
- **Value**: The unique session token
- **Path**: Available across the entire application
- **Expiration**: Set to 30 days from creation
- **HttpOnly**: Prevents JavaScript from accessing the cookie (protects against XSS attacks)
- **SameSite**: Lax mode provides protection against CSRF attacks while allowing normal navigation

### Input Validation

**Server-Side Validation:**

- Email format validation
- Password length requirements (minimum 8 characters)
- Required field validation
- SQL injection prevention via parameterized queries

**Client-Side Enhancement:**

- HTML5 form validation attributes
- Real-time error messages
- Field-specific validation feedback

### Security Headers

**Implemented:**

- HttpOnly cookies (prevents JavaScript access)
- SameSite=Lax (CSRF protection)

**Recommended for Production:**

- HTTPS enforcement (TLS)
- X-Frame-Options: DENY
- X-Content-Type-Options: nosniff
- Content-Security-Policy
- Strict-Transport-Security

## Deployment Architecture

### Docker Configuration

**Application Container:**

The application is packaged in a Docker container through these steps:

1. Start with Go 1.25 development environment
2. Set up application working directory
3. Copy dependency configuration files
4. Download all required dependencies
5. Copy application source code
6. Compile the application into a single executable file
7. Configure to listen on port 8080
8. Set the executable to run when container starts

**Database Container:**

The database runs in a separate container with:

- PostgreSQL version 15 (official image)
- Persistent storage volume (data survives container restarts)
- Environment variables for database name, username, and password

### Docker Compose Setup

**Container Orchestration:**

Docker Compose coordinates both containers:

**Application Service:**

- Builds from the Dockerfile in the project
- Exposes port 8080 to the host machine
- Waits for database to be ready before starting
- Connects to database using environment variables

**Database Service:**

- Uses official PostgreSQL 15 image
- Stores data in a named volume for persistence
- Configured with database name "movey"
- Sets up default credentials for development

### Production Considerations

**Scalability:**

- Connection pooling enabled for concurrent requests
- Stateless application design (sessions in database)
- Horizontal scaling ready with load balancer

**Monitoring:**

- Application logging for debugging
- Error tracking for production issues
- Performance metrics for optimization

**Backup Strategy:**

- Database backup scheduling
- Configuration backup
- Code versioning with Git

## Conclusion

This design document provides a comprehensive overview of the Movey application architecture, from database schema to deployment configuration. The design emphasizes security, scalability, and maintainability while delivering a responsive user experience. The modular architecture allows for future enhancements and feature additions without major structural changes.

---

**Document Version:** 1.0  
**Last Updated:** November 2025  
**Maintained By:** Rares Nagy
