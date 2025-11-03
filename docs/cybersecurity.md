# Cybersecurity Implementation in Movey

**Author:** Rares Nagy  
**Course:** Fontys University of Applied Sciences  
**Date:** October 2025

## Overview

This document outlines the cybersecurity measures implemented in the Movey event management application. Security was a primary consideration throughout the development process, focusing on protecting user data, preventing unauthorized access, and ensuring secure communication between client and server.

## Security Principles Applied

### 1. Defense in Depth

Multiple layers of security were implemented:

- Secure password hashing at the application layer
- Session-based authentication with secure cookies
- Database-level constraints and foreign key protections
- Input validation and sanitization

### 2. Principle of Least Privilege

- Users can only access their own sessions
- Event operations require valid authentication
- Database queries use parameterized statements to prevent SQL injection

### 3. Secure by Default

- All authentication endpoints require explicit validation
- Cookies are configured with security flags by default
- Failed authentication attempts provide generic error messages

## Password Security Implementation

### Argon2ID Algorithm Choice

The application uses **Argon2ID** for password hashing, which was chosen for the following reasons:

```go
const (
    Memory      = 64 * 1024 // 64 MiB memory usage
    Time        = 3         // 3 iterations
    Parallelism = 2         // 2 parallel threads
    SaltLength  = 16        // 16-byte salt
    KeyLength   = 32        // 32-byte output key
)
```

**Why Argon2ID?**

- **Memory-hard function**: Resistant to GPU and ASIC attacks
- **Time-memory trade-off resistant**: Balanced approach between Argon2i and Argon2d
- **Industry standard**: Winner of the Password Hashing Competition (2015)
- **Configurable parameters**: Allows tuning for security vs. performance

### Password Hashing Process

1. **Salt Generation**: Each password gets a unique 16-byte cryptographically secure random salt
2. **Key Derivation**: Argon2ID derives a 32-byte key using the configured parameters
3. **Encoding**: The result is encoded in a standardized format:

   ```
   $argon2id$v=19$m=65536,t=3,p=2$<base64-salt>$<base64-hash>
   ```

### Security Benefits

- **Rainbow table protection**: Unique salts prevent precomputed hash attacks
- **Brute force resistance**: High memory and time costs make attacks expensive
- **Timing attack prevention**: Constant-time comparison using `subtle.ConstantTimeCompare`

## Session Management Security

### Secure Cookie Configuration

```go
clientCookie := http.Cookie{
    Name:     "session-token",
    Value:    tokenUUID,           // UUID v4 for unpredictability
    Path:     "/",                 // Application-wide access
    Expires:  time.Now().Add(time.Hour * 24 * 30), // 30-day expiration
    HttpOnly: true,                // Prevents XSS access via JavaScript
    SameSite: http.SameSiteLaxMode, // CSRF protection
}
```

### Session Token Security

- **UUID Generation**: Uses Google's UUID library for cryptographically secure tokens
- **Database Storage**: Session tokens are stored server-side for validation
- **Automatic Expiration**: Sessions expire after 30 days and are validated on each request
- **Secure Cleanup**: Logout properly removes sessions from both client and server

### Protection Against Common Attacks

**Cross-Site Scripting (XSS):**

- `HttpOnly` flag prevents JavaScript access to session cookies
- Server-side template rendering reduces XSS attack surface

**Cross-Site Request Forgery (CSRF):**

- `SameSite=Lax` provides CSRF protection for most scenarios
- Session validation on all protected endpoints

**Session Hijacking:**

- Secure token generation with high entropy
- Server-side session validation
- Automatic session expiration

## Input Validation and Sanitization

### Form Data Protection

All user inputs are validated at multiple levels:

```go
// Required field validation
if username == "" || email == "" || password == "" {
    http.Redirect(w, r, "/signup?error=All+fields+are+required", http.StatusSeeOther)
    return
}

// Password strength requirements
if len(password) < 8 {
    http.Redirect(w, r, "/signup?error=Password+must+be+at+least+8+characters+long", http.StatusSeeOther)
    return
}
```

### SQL Injection Prevention

The application uses **sqlc** for type-safe SQL queries, which automatically handles parameterization:

```sql
-- Parameterized query example
SELECT u.name FROM users u
JOIN events e ON e.creator_id = u.id
WHERE e.id = $1;
```

Benefits:

- Automatic SQL injection prevention
- Type safety at compile time
- No manual string concatenation in queries

## Database Security

### Foreign Key Constraints

Database integrity is protected through foreign key relationships:

```sql
-- Event attendees reference valid events and users
ALTER TABLE event_atendees
ADD CONSTRAINT event_atendees_event_id_fkey
FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE;
```

### Data Integrity

- Cascading deletes ensure data consistency
- Non-null constraints on critical fields
- Unique constraints on usernames and emails

## Error Handling and Information Disclosure

### Secure Error Messages

The application provides generic error messages to prevent information leakage:

```go
// Generic error for authentication failures
http.Redirect(w, r, "/login?error=Invalid+email+or+password", http.StatusSeeOther)
```

This prevents attackers from:

- Enumerating valid email addresses
- Distinguishing between "user not found" and "wrong password"
- Gaining information about system internals

### Logging Strategy

Detailed logging is implemented for security monitoring while avoiding sensitive data exposure:

```go
log.Printf("Login attempt - email: '%s', password length: %d", email, len(password))
// Note: Password content is never logged, only length
```

## Security Considerations for Production

### Additional Measures Recommended

1. **HTTPS Enforcement**: All production deployments should use TLS
2. **Rate Limiting**: Implement request rate limiting to prevent brute force attacks
3. **Security Headers**: Add headers like `X-Frame-Options`, `X-Content-Type-Options`
4. **Content Security Policy**: Implement CSP to prevent XSS attacks
5. **Database Encryption**: Use encrypted storage for sensitive data at rest

### Monitoring and Alerting

The current logging framework provides foundation for:

- Failed authentication attempt monitoring
- Session anomaly detection
- Unusual access pattern identification

## Conclusion

The Movey application implements multiple layers of security controls following industry best practices. The combination of strong password hashing, secure session management, input validation, and database protection provides a robust security foundation. The implementation demonstrates understanding of modern web application security principles and provides a secure platform for event management functionality.

The security measures implemented show consideration for the OWASP Top 10 vulnerabilities and follow established cybersecurity frameworks, making the application suitable for handling user data in a secure manner.
