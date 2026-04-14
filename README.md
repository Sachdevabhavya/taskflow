# TaskFlow API

A robust, containerized REST API for task and project management, built with Go and PostgreSQL.

## 1. Overview
TaskFlow is a backend task management system designed to handle relational data, secure authentication, and precise state management. Users can register, create projects, and manage tasks within those projects. 

**Tech Stack:**
* **Language:** Go (Golang) 1.25
* **Database:** PostgreSQL 15
* **Routing:** Standard Library `net/http` (Go 1.22+ routing)
* **Authentication:** JWT (JSON Web Tokens) & bcrypt password hashing
* **Infrastructure:** Docker & Docker Compose (Multi-stage builds)
* **Logging:** Structured JSON logging via `log/slog`

## 2. Architecture Decisions
* **Native Go Routing:** Utilized the new Go 1.22 `http.ServeMux` features (like `r.PathValue`) to handle path parameters natively, avoiding bulky third-party routers like Gin or Gorilla Mux for a leaner binary.
* **Custom Middleware:** Centralized JWT validation and structured logging using custom middleware wrappers to ensure DRY (Don't Repeat Yourself) code and secure endpoints.
* **Multi-stage Docker Builds:** Implemented to keep the final production image extremely small and secure by compiling the Go binary in an Alpine builder environment and dropping the source code.
* **SQL Null Handling:** Used `sql.NullString` in the Repository layer to gracefully handle optional fields (like Task Assignees and Due Dates) without causing Go to panic on missing data.
* **Graceful Shutdown:** Implemented `os.Signal` handling to allow the server to finish processing active requests before shutting down via SIGTERM.

## 3. Running Locally
To run this project, you only need to have [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed.

```bash
# Clone the repository
git clone https://github.com/Sachdevabhavya/taskflow.git
cd taskflow-Bhavya

# Set up environment variables
cp .env.example .env

# Spin up the application (API + Database + Migrations)
docker compose up --build -d

# Verify the server is running (Should return {"status": "ok"})
curl http://localhost:4000/health