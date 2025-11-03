# Media Orientation: Frontend Development in Movey

**Author:** Rares Nagy  
**Course:** Fontys University of Applied Sciences  
**Date:** November 2025

## Overview

This document outlines the frontend development approach used in the Movey event management application. The frontend combines modern web technologies with a component-based architecture to create an interactive, responsive, and user-friendly interface. The development emphasizes progressive enhancement, semantic HTML, and real-time user interactions.

## Frontend Architecture

### Component-Based Design with Templ

The application uses **Templ**, a Go-based templating engine that provides type-safe HTML generation with Go integration.

#### Component Structure

```
internal/components/
├── base.templ          # Layout foundation and navigation
├── home.templ          # Landing page component
├── login.templ         # Authentication forms
├── signup.templ        # User registration forms
├── feed.templ          # Event listing page
├── create-event.templ  # Event creation form
└── event-card.templ    # Individual event display component
```

**Benefits of Templ:**

- **Type Safety**: Compile-time validation of templates and data binding
- **Go Integration**: Direct access to Go structs and functions in templates
- **Performance**: Templates are compiled to Go code for optimal performance
- **Developer Experience**: IDE support with syntax highlighting and error checking

### Progressive Enhancement with HTMX

The application implements **HTMX** for dynamic interactions without requiring complex JavaScript frameworks.

#### HTMX Implementation Examples

**Real-time Participant Counting:**

```html
<span
  class="participant-count"
  hx-get="/api/events/123/participants/count"
  hx-trigger="load, participantUpdate from:body"
  hx-swap="innerHTML"
>
  Loading...
</span>
```

**Dynamic Event Joining:**

```html
<button
  class="join-btn"
  hx-post="/api/events/123/join"
  hx-trigger="click"
  hx-swap="outerHTML"
  hx-on::after-request="htmx.trigger('body', 'participantUpdate')"
>
  Join Event
</button>
```

**Author Information Loading:**

```html
<span
  class="author"
  hx-get="/api/events/123/creator"
  hx-trigger="load"
  hx-swap="innerHTML"
>
  Loading author...
</span>
```

#### HTMX Benefits Applied

1. **Minimal JavaScript**: Complex interactions without heavy JavaScript frameworks
2. **Progressive Enhancement**: Works with JavaScript disabled (graceful degradation)
3. **Real-time Updates**: Seamless UI updates without page refreshes
4. **Server-Side Rendering**: Maintains SEO benefits while adding interactivity

### CSS Architecture and Design System

#### Design Token System

The application implements a consistent design system using CSS custom properties:

```css
:root {
  --color-primary: #31572c; /* Deep forest green */
  --color-secondary: #132a13; /* Dark forest green */
  --color-accent: #ecf39e; /* Light yellow-green */
  --color-background: #31572c; /* Primary background */
  --color-foreground: #90a955; /* Content containers */
}
```

**Design Philosophy:**

- **Nature-inspired palette**: Reflects the "movey" outdoor event theme
- **High contrast**: Ensures accessibility and readability
- **Consistent spacing**: Uses relative units for responsive design

#### Typography Strategy

```css
body {
  font-family: "Kanit", sans-serif;
}
```

**Kanit Font Choice Rationale:**

- **Modern appearance**: Clean, geometric design
- **Excellent readability**: Clear distinction between characters
- **Google Fonts integration**: Reliable CDN delivery
- **Multi-weight support**: Flexible typography hierarchy

#### Responsive Component Design

**Event Card Component Styling:**

```css
.card {
  background-color: var(--color-foreground);
  width: 70vw; /* Responsive width */
  margin: 8% auto; /* Centered with vertical spacing */
  transition: height 0.3s ease; /* Smooth expand/collapse */
}

.card.collapsed {
  height: 20vh;
  overflow: hidden;
}

.card.collapsed .content {
  display: -webkit-box;
  -webkit-line-clamp: 3; /* Text truncation */
  -webkit-box-orient: vertical;
}
```

### Interactive JavaScript Components

#### Minimal JavaScript Philosophy

The application uses minimal, focused JavaScript for enhanced user experience:

**Event Card Interaction (eventcard.js):**

```javascript
function toggleCard(button) {
  const card = button.closest(".card");

  if (card.classList.contains("collapsed")) {
    card.classList.remove("collapsed");
    button.textContent = "Show less";
  } else {
    card.classList.add("collapsed");
    button.textContent = "Read more...";
  }
}
```

**Progressive Enhancement Pattern:**

1. **Base functionality**: Works without JavaScript (server-side rendering)
2. **Enhanced experience**: JavaScript adds smooth transitions and interactions
3. **Graceful degradation**: Core features remain accessible if JavaScript fails

### User Experience Design Patterns

#### Navigation Design

**Dynamic Navigation System:**

```go
if username != "" {
    // Authenticated user navigation
    <a href="/create-event">
        <li>Create Event</li>
    </a>
    <li onclick="logout()">Logout</li>
} else {
    // Guest navigation
    <a href="/login">
        <li>Login</li>
    </a>
    <a href="/signup">
        <li>Sign Up</li>
    </a>
}
```

**Navigation Benefits:**

- **Context-aware**: Shows relevant options based on authentication state
- **Consistent positioning**: Fixed header for persistent access
- **Clear visual hierarchy**: Distinct styling for different action types

#### Form Design and Validation

**Client-Side and Server-Side Validation:**

```go
// Server-side validation example
if len(password) < 8 {
    http.Redirect(w, r, "/signup?error=Password+must+be+at+least+8+characters+long", http.StatusSeeOther)
    return
}
```

**Error Display Pattern:**

```html
if errorMsg != "" {
<div class="error-message">{ errorMsg }</div>
}
```

**Form UX Principles:**

- **Immediate feedback**: Clear error messages with specific guidance
- **Consistent styling**: Unified error presentation across forms
- **Accessibility**: Proper labeling and semantic HTML structure

### Performance Optimization

#### Loading Strategy

**Efficient Resource Loading:**

```html
<head>
  <!-- Critical CSS loaded first -->
  <link rel="stylesheet" href="/static/css/style.css" />

  <!-- HTMX from CDN with integrity check -->
  <script
    src="https://cdn.jsdelivr.net/npm/htmx.org@2.0.7/dist/htmx.min.js"
    integrity="sha384-ZBXiYtYQ6hJ2Y0ZNoYuI+Nq5MqWBr+chMrS/RkXpNzQCApHEhOt2aY8EJgqwHLkJ"
    crossorigin="anonymous"
  ></script>

  <!-- Custom JavaScript loaded after -->
  <script src="/static/js/eventcard.js"></script>
</head>
```

#### Real-time Updates

**Optimized HTMX Configuration:**

```javascript
// Ensure credentials are included with HTMX requests
document.addEventListener("DOMContentLoaded", function () {
  document.body.addEventListener("htmx:configRequest", function (evt) {
    evt.detail.credentials = "same-origin";
  });
});
```

### Accessibility Considerations

#### Semantic HTML Structure

- **Proper heading hierarchy**: Logical content structure for screen readers
- **Form labels**: Explicit associations between labels and inputs
- **Button semantics**: Clear action indicators with proper ARIA attributes
- **Keyboard navigation**: All interactive elements accessible via keyboard

#### Visual Accessibility

- **Color contrast**: High contrast ratios meet WCAG guidelines
- **Font sizing**: Relative units allow user font size preferences
- **Focus indicators**: Clear visual feedback for keyboard navigation
- **Responsive design**: Works across device sizes and orientations

### Browser Compatibility

#### Progressive Enhancement Strategy

1. **Base layer**: Works in all browsers with basic HTML/CSS
2. **Enhancement layer**: HTMX adds interactivity in modern browsers
3. **Polish layer**: CSS animations and advanced features where supported

#### Fallback Mechanisms

- **No JavaScript**: Core functionality remains through server-side rendering
- **Older browsers**: Graceful degradation of visual enhancements
- **Slow connections**: Minimal payload with efficient loading strategies

## Technology Integration

### Frontend-Backend Communication

**RESTful API Integration:**

- **GET** `/api/events/{id}/creator` - Fetch event author
- **GET** `/api/events/{id}/participants/count` - Get participant count
- **POST** `/api/events/{id}/join` - Join event action

**HTMX Communication Pattern:**

1. User interaction triggers HTMX request
2. Server responds with HTML fragment
3. HTMX updates specific DOM elements
4. Visual feedback provides immediate user response

### Build Process

**Template Compilation:**

```bash
templ generate  # Compiles .templ files to .go files
go build       # Compiles final binary with embedded templates
```

**Static Asset Serving:**

- CSS and JavaScript served directly by Go HTTP server
- Efficient caching headers for production deployment
- No build step required for CSS/JS development

## Conclusion

The Movey frontend demonstrates a modern approach to web development that prioritizes:

1. **Performance**: Server-side rendering with selective client-side enhancement
2. **Maintainability**: Component-based architecture with type-safe templates
3. **User Experience**: Smooth interactions with real-time updates
4. **Accessibility**: Semantic HTML with progressive enhancement
5. **Developer Experience**: Integrated tooling with Go ecosystem benefits

The combination of Templ, HTMX, and focused CSS creates a robust frontend that balances modern functionality with fundamental web principles. This approach provides excellent performance characteristics while maintaining development efficiency and user accessibility.

The media orientation showcases understanding of contemporary frontend development practices while avoiding unnecessary complexity, resulting in a maintainable and efficient web application suitable for both development and production environments.
