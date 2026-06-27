# ObservAI

**One gateway to monitor, manage and control all your API traffic.**

## Project Structure

- `apps/`
  - `api/`: Go 1.24 backend using Gin and GORM (PostgreSQL).
  - `web/`: Next.js 15 App Router frontend.
- `packages/`
  - `validation/`: Shared Zod schemas.
  - `api-client/`: Centralized Axios client.
  - `ui/`: Shared React components.
  - `types/`: Shared TypeScript interfaces.
- `infra/`: Infrastructure configs (Postgres, Docker).

## Getting Started

### Prerequisites

- Node.js 20+
- pnpm 9+
- Go 1.24+
- Docker & Docker Compose

### Local Setup

1. **Install dependencies:**
   ```bash
   pnpm install
   ```

2. **Configure environment:**
   Copy `.env.example` to `.env`.

3. **Start infrastructure (Postgres):**
   ```bash
   make docker-up
   ```

4. **Run migrations:**
   ```bash
   make migrate-up
   ```

5. **Run development servers:**
   ```bash
   make dev
   ```

## Phase 2: Authentication & Project Management (Implemented)

### Backend Enhancements
- **Clean Architecture:** Fully implemented Handler -> Service -> Repository layers.
- **Dependency Injection:** Services and Repositories are injected into handlers and routes.
- **Advanced Auth:** JWT Access tokens (15m) + DB-Revocable Refresh tokens (7d).
- **Ownership Validation:** Projects are strictly separated by user; unauthorized access is blocked at the service level.
- **Migrations:** Included production-ready SQL migrations for all tables.

### API Endpoints
- **Auth:**
  - `POST /api/v1/auth/signup`
  - `POST /api/v1/auth/login`
  - `POST /api/v1/auth/refresh`
  - `GET /api/v1/auth/me` (Protected)
- **Projects (Protected):**
  - `GET /api/v1/projects`
  - `POST /api/v1/projects`
  - `GET /api/v1/projects/:id`
  - `PATCH /api/v1/projects/:id`
  - `DELETE /api/v1/projects/:id`

### Frontend Enhancements
- **Auth Provider:** Global context for session persistence and route protection.
- **Dashboard:** Overview dashboard with project counts and recent activity.
- **Project Manager:** Full CRUD interface using TanStack Query mutations and optimistic updates.
- **Validation:** Shared Zod schemas used across both apps.

## Architecture Highlights

- **UUIDs:** All tables use UUIDs as primary keys.
- **Logging:** Native `log/slog` for structured logging.
- **Unified Response:** Consistent JSON responses for all API endpoints.

## Makefile Commands

- `make dev`: Run all apps in dev mode.
- `make docker-up`: Start Docker services.
- `make migrate-up`: Run database migrations.
- `make test`: Run tests across the monorepo.
