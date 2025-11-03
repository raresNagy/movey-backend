# Movey: Event Management Application - Project Introduction

**Author:** Rares Nagy  
**Course:** Fontys University of Applied Sciences  
**Academic Period:** Semester 2, 2025  
**Project Type:** Individual Software Development Assignment

## Executive Summary

This document collection represents the comprehensive development of **Movey**, a web-based event management application designed to facilitate social event organization and participation tracking. The project addresses the challenge of coordinating social events through traditional methods (group chats, spreadsheets) by providing a centralized platform with secure user authentication, real-time event creation and discovery, one-click participation, and live attendance counting. Built using Go, PostgreSQL, and modern frontend technologies (Templ, HTMX), the application demonstrates practical implementation of software engineering principles, cybersecurity best practices, and responsive user interface design. The primary stakeholders include Fontys University instructors evaluating technical competency across multiple learning domains (software engineering, cybersecurity, and media/frontend development), while secondary stakeholders encompass end users seeking streamlined event management capabilities and the broader development community interested in reference implementations of modern web application patterns.

## Sprint Overview

The development of Movey followed a structured sprint approach with clear phases for planning, implementation, and verification. **Week 1** focused on planning and design activities, where I created the Entity Relationship Diagram to model the database schema, designed the system architecture with its layered structure, and defined the API endpoints and user interface components. I selected the technology stack (Go, PostgreSQL, Templ, HTMX) and established the project structure with Docker containerization for consistent development and deployment environments. **Weeks 2-3** comprised the core development phase, implementing user authentication with Argon2ID password hashing and session management, building the database layer with sqlc for type-safe queries, creating the Templ components for the user interface, integrating HTMX for dynamic interactions, and developing the event management features including creation, joining, and real-time participant counting. This phase also included implementing security measures such as input validation, CSRF protection, and secure cookie handling. **Week 4** was dedicated to verification and refinement, where I conducted comprehensive testing of authentication flows, event operations, and database integrity, refined the user interface with expandable event cards and improved error messaging, optimized database queries and connection pooling to fix concurrency issues, and created the technical documentation covering cybersecurity implementation, frontend development approach, and software engineering practices. The sprint goal was successfully achieved: delivering a functional event management application that demonstrates technical competency across multiple domains while maintaining code quality, security standards, and professional documentation suitable for academic evaluation.

## Stakeholders

### Primary Stakeholders

**Academic Institution (Fontys University):**

- **Role**: Educational oversight and evaluation
- **Interest**: Assessment of technical competency, software engineering practices, and learning outcomes
- **Deliverables**: Working application, technical documentation, and demonstration of academic standards

**Course Instructors:**

- **Role**: Technical assessment and grading
- **Interest**: Evaluation of code quality, architecture decisions, security implementation, and documentation completeness
- **Requirements**: Demonstrable application of course concepts in cybersecurity, software engineering, and media/frontend development

### Secondary Stakeholders

**End Users (Event Organizers):**

- **Role**: Create and manage events
- **Needs**: Simple event creation process, visibility into participant numbers, reliable platform
- **Benefits**: Streamlined event management without external tools

**End Users (Event Participants):**

- **Role**: Discover and join events
- **Needs**: Easy event discovery, quick registration process, real-time attendance information
- **Benefits**: Centralized platform for social event participation

**Development Community:**

- **Role**: Code review and best practices validation
- **Interest**: Open-source contribution potential, implementation patterns, technology choices
- **Value**: Reference implementation for Go web applications with modern frontend techniques

## Technical Scope

### Core Technologies

**Backend Infrastructure:**

- Go 1.25 for application logic and HTTP server
- PostgreSQL for relational data storage
- Docker for containerization and deployment

**Frontend Architecture:**

- Templ for type-safe HTML templating
- HTMX for dynamic user interactions without heavy JavaScript
- Custom CSS with design token system

**Security Implementation:**

- Argon2ID password hashing
- Session-based authentication with secure cookies
- Input validation and SQL injection prevention

### Key Features Delivered

1. **User Authentication System**

   - Secure registration with password validation
   - Login/logout functionality with session management
   - Dynamic navigation based on authentication state

2. **Event Management**

   - Event creation with automatic creator assignment
   - Event feed displaying all available events
   - Event detail expansion with "read more" functionality

3. **Participation System**

   - One-click event joining
   - Real-time participant counting
   - Duplicate participation prevention
   - Author attribution for each event

4. **Database Architecture**
   - Entity Relationship Diagram-based design
   - Normalized schema (3NF) for data integrity
   - Foreign key constraints with cascade operations

## Project Constraints

### Time Constraints

- Academic semester timeline
- Deliverable submission deadlines
- Balanced with other coursework requirements

### Technical Constraints

- Individual development (no team collaboration)
- Self-hosted infrastructure considerations
- Academic resource availability

### Scope Constraints

- Focus on core functionality over advanced features
- Emphasis on demonstrating learning outcomes
- Documentation requirements for academic assessment

## Learning Objectives Addressed

This project demonstrates competency in:

1. **Software Engineering**

   - System architecture design and implementation
   - Database modeling with ERD methodology
   - API design following RESTful principles
   - Version control and deployment strategies

2. **Cybersecurity**

   - Secure password storage with modern hashing algorithms
   - Session management and authentication flows
   - Input validation and injection attack prevention
   - Error handling without information leakage

3. **Media/Frontend Development**

   - Component-based UI architecture
   - Progressive enhancement with HTMX
   - Responsive design with semantic HTML
   - CSS design systems and accessibility

4. **Professional Development**
   - Technical documentation writing
   - Code organization and maintainability
   - Production deployment considerations
   - Academic presentation standards

## Document Collection Overview

This portfolio includes three comprehensive technical documents:

### 1. Cybersecurity Implementation

**Focus**: Security architecture and data protection measures  
**Key Topics**: Password hashing, session management, attack prevention, secure coding practices  
**Purpose**: Demonstrates understanding of security principles in web application development

### 2. Media Orientation (Frontend Development)

**Focus**: User interface design and interactive features  
**Key Topics**: Templ components, HTMX integration, CSS architecture, progressive enhancement  
**Purpose**: Showcases modern frontend development approaches and UX considerations

### 3. Software Engineering (System & Database Design)

**Focus**: Architecture decisions and data modeling  
**Key Topics**: Layered architecture, ERD methodology, API design, scalability considerations  
**Purpose**: Illustrates systematic approach to application design and implementation

## Success Criteria

The project is considered successful based on:

**Functional Requirements:**

- ✅ Users can register and authenticate securely
- ✅ Users can create events and describe them
- ✅ Users can browse and join events
- ✅ System displays real-time participant counts
- ✅ Application maintains data integrity across operations

**Technical Requirements:**

- ✅ Secure implementation following industry best practices
- ✅ Clean architecture with separation of concerns
- ✅ Proper database design with normalized schema
- ✅ Responsive user interface with progressive enhancement
- ✅ Docker-based deployment for consistency

**Academic Requirements:**

- ✅ Comprehensive technical documentation
- ✅ Demonstration of learning outcomes
- ✅ Professional code quality and organization
- ✅ Clear explanation of design decisions and trade-offs

## Conclusion

The Movey project represents a holistic approach to web application development, integrating security, user experience, and robust engineering practices. This collection of documents provides academic evaluators with detailed insight into the technical implementation, design decisions, and learning outcomes achieved throughout the development process.

The application serves as both a functional event management platform and an educational demonstration of modern web development practices suitable for real-world application deployment. The comprehensive documentation ensures that stakeholders can understand not just what was built, but why specific technical decisions were made and how they align with industry standards and academic learning objectives.

---

**Repository**: [github.com/raresNagy/movey](https://github.com/raresNagy/movey)  
**Documentation Location**: `docs/exports/`  
**Submission Date**: November 2025
