# Santen App - Fullstack Architecture 🚀

## Architecture Overview
- **Frontend**: React + TypeScript + Vite with Premium Glassmorphism Vanilla CSS.
- **Backend**: Golang 1.22+ Standard Library (Clean Architecture).
- **Database**: PostgreSQL 15.
- **DevOps**: Docker, Docker Compose, Multi-stage builds.

## Setup Guides

### 1. Requirements
- Docker & Docker Compose
- Golang 1.22+
- Node.js 20+
- `golang-migrate` CLI (https://github.com/golang-migrate/migrate)

### 2. Local Development 💻

1. **Start the Database**
   ```bash
   make dev-db
   ```
2. **Run Migrations**
   ```bash
   make migrate-up
   ```
3. **Start the Backend Server**
   ```bash
   make run
   # Runs on http://localhost:8080
   ```
4. **Start the Frontend App**
   ```bash
   cd frontend
   npm run dev
   # Runs on http://localhost:5173
   ```

### 3. Staging Environment 🧪
Staging mimicks the production build using Docker containers but maps frontend to port `5173`.
```bash
docker compose -f deploy/docker-compose.staging.yml up --build -d
```
Don't forget to run your migrations against the staging DB!

### 4. Production Environment 🛳️
Production fully isolates the application and mounts volumes safely.
```bash
docker compose -f deploy/docker-compose.prod.yml up --build -d
```
