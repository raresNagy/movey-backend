# Movey - Event Management Application

**Student:** Rares Nagy  
**Course:** Fontys University of Applied Sciences  
**Project:** Second semester assignment

## Project Description

Movey is a web-based event management application built with Go, PostgreSQL, and HTMX. Users can create accounts, log in, create events, and join events created by others. The application features real-time updates and a responsive user interface.

## Features

- User registration and authentication
- Event creation and management
- Join/leave events functionality
- Real-time participant counting
- Event author display
- Responsive web design

## Technology Stack

- **Backend:** Go 1.25 with pgx/pgxpool for database connections
- **Database:** PostgreSQL with sqlc for type-safe queries
- **Frontend:** HTML templates with Templ, HTMX for dynamic updates
- **Styling:** Custom CSS
- **Deployment:** Docker & Docker Compose

## Running the Application

### Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (Windows/Mac/Linux)
- Git (usually included with Docker Desktop on Windows)

### For Teachers/Evaluators

1. **Extract/Download the project**

   - If downloaded from Canvas, extract the ZIP file to your desired location
   - Or clone from GitHub:

   ```bash
   git clone https://github.com/raresNagy/movey.git
   ```

2. **Navigate to the project directory**

   **Windows (Command Prompt/PowerShell):**

   ```cmd
   cd movey
   ```

   **macOS/Linux (Terminal):**

   ```bash
   cd movey
   ```

3. **Start the application**

   **Windows:**

   ```cmd
   docker-compose up --build
   ```

   **macOS/Linux:**

   ```bash
   docker-compose up --build
   ```

4. **Access the application**
   - Open your web browser
   - Navigate to: `http://localhost:8080`
   - The application will be running with a PostgreSQL database

### Testing the Application

1. **Create a new account** by clicking "Sign Up"
2. **Log in** with your credentials
3. **Create events** using the "Create Event" button in the navigation
4. **Join events** created by other users
5. **View participant counts** and event authors

### Useful Docker Commands

**Stop the application:**

```cmd
docker-compose down
```

**View application logs:**

```cmd
docker-compose logs -f
```

**Reset the database (start fresh):**

```cmd
docker-compose down -v
docker-compose up --build
```

**Access database directly (for debugging):**

```cmd
docker-compose exec db psql -U postgres -d movey
```

### Troubleshooting

**Port conflicts:** If you get errors about ports being in use, make sure no other applications are using ports 8080 or 5432.

**Windows-specific:**

- Make sure Docker Desktop is running before executing commands
- Use Command Prompt or PowerShell as Administrator if you encounter permission issues
- If using WSL2, ensure it's properly configured with Docker Desktop

**For all systems:**

- Ensure Docker has at least 2GB of RAM allocated
- Wait for all services to start completely (may take 1-2 minutes on first run)
