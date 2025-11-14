smartlog-full
=============
smartlog-full is a lightweight full-stack logging/analysis prototype composed of a Go backend and a JavaScript frontend. It provides basic user registration/login and endpoints to submit and analyze logs, plus a simple analyses listing endpoint.

Table of contents
- Features
- Repo layout
- Requirements
- Quick start
  - Run with Docker Compose
  - Run backend locally
  - Run frontend locally
- Configuration
- Endpoints
- Build
- Testing
- Contributing
- License
- Contact

Features
- User registration and login
- Submit logs for analysis
- Analyze a log payload via API
- List previous analyses
- Simple SQL-based persistence and migrations

Repository layout
- backend/            — Go backend (main entry: backend/main.go)
- frontend/           — JavaScript frontend (dev/build managed in this directory)
- docker-compose.yml  — compose file included for running services together
- LICENSE             — GPL-3.0 license

Requirements
- Go (recommended >= 1.20)
- Node.js + npm or yarn (for frontend)
- PostgreSQL (or a compatible DB described by DSN)
- Docker & Docker Compose (optional, recommended for quick start)

Quick start

Run with Docker Compose
1. Ensure Docker and Docker Compose are installed.
2. From the repository root:
   docker-compose up --build
3. Services and ports are configured in docker-compose.yml — check that file for exact port mappings. Visit the frontend at the mapped web port (or call backend /api endpoints directly).

Run the backend locally
1. cd backend
2. Build and run:
   go build -o smartlog ./...
   ./smartlog -dsn "postgres://postgres:postgres@db:5432/smartlog?sslmode=disable" -addr ":8080"
   OR (for development)
   go run .

Notes from code:
- Default DSN flag: postgres://postgres:postgres@db:5432/smartlog?sslmode=disable
- Default bind address flag: :8080
- The server expects a migration SQL file (migrate.sql) by default. You may set MIGRATE_SQL_PATH to point to a different path.

Run the frontend locally
1. cd frontend
2. Install dependencies:
   npm install
   or
   yarn
3. Start dev server:
   npm run dev
   or
   npm start
4. Frontend communicates with backend /api endpoints — adjust base URL in the frontend config if needed.

Configuration / Environment
- Backend flags (command-line):
  - -dsn string : Postgres DSN (default in code)
  - -addr string: HTTP bind address (default ":8080")
- Environment variables:
  - MIGRATE_SQL_PATH: optional path to migrate.sql (if not set, migrate.sql is expected at working directory)
- Add other env vars as the project evolves (JWT secrets, SMTP, third-party credentials).

API Endpoints (observed in backend/main.go)
- POST /api/register   — register a new user
- POST /api/login      — login and obtain credentials/session
- POST /api/analyze    — submit a payload for analysis
- GET  /api/analyses   — list past analyses

Database & Migrations
- The backend calls initDB(dsn) and migrate() on startup. Provide a working Postgres DSN and ensure migrate.sql (or MIGRATE_SQL_PATH) is present to run DB migrations.

Build
- Backend:
  go build -o smartlog ./...
- Frontend:
  npm run build
  or
  yarn build

Tests
- No explicit tests detected in the inspected files. Run:
  go test ./...
  and configure frontend test scripts if added.

Contributing
- Fork the repository
- Create a feature branch
- Add tests and update documentation
- Open a PR describing the changes

License
This project is licensed under the GNU General Public License v3.0 — see LICENSE for details.

Contact
- Maintainer: pabbyshala (GitHub: https://github.com/pabbyshala)

