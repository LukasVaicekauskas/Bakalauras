# Family tree

Full-stack family tree application: **React + Vite** frontend, **Go** API, **PostgreSQL** database.

## Requirements

- **Node.js** (current LTS recommended) and **npm**
- **Go** 1.22+ (see `backend_app/go.mod` for the toolchain used in Docker)
- **Docker** and **Docker Compose** (optional, for the all-in-one stack)

---

## Run the project

### Option A - Docker Compose (simplest)

From the repository root:

```bash
docker compose up --build
```

- **Web UI:** http://localhost:3000
- **API:** http://localhost:8080
- **PostgreSQL:** `localhost:5432` (user/password/db: `postgres` / `postgres` / `familytree`)

Stop with `Ctrl+C` or `docker compose down`.

### Option B - Local development

1. **PostgreSQL** - create database `familytree` (or use the `postgres` service only:
   `docker compose up postgres`).

2. **Backend** - from `backend_app`:

   ```bash
   export DATABASE_URL="postgres://postgres:postgres@127.0.0.1:5432/familytree?sslmode=disable"
   export ADDR=":8080"
   go run ./cmd/server
   ```

3. **Frontend** - from `frontend_app` (in another terminal):

   ```bash
   npm install
   npm run dev
   ```

   Open **http://localhost:5173**. The dev server proxies `/api` to **http://127.0.0.1:8080**, so the API must be running for auth and tree features.

4. **Production-like frontend build** (optional):

   ```bash
   cd frontend_app
   npm run build
   npm run preview
   ```

---

## Tests

All commands below assume dependencies are installed (`npm install` in `frontend_app`, Go modules in `backend_app`).

### Backend - Go unit tests

From `backend_app`:

```bash
go test ./...
```

With coverage:

```bash
go test -cover ./...
```

### Frontend - Vitest (unit / component tests)

From `frontend_app`:

```bash
npm test
```

Runs `vitest run` over `src/**/*.test.ts` and `src/**/*.test.tsx`.

Watch mode during development:

```bash
npx vitest
```

### Frontend - coverage (Vitest + v8)

From `frontend_app`:

```bash
npm run test:coverage
```

HTML report is generated under `frontend_app/coverage/` (see Vitest config).

### Frontend - Playwright (E2E)

E2E tests start **Vite** automatically unless you opt out. They expect the **API** to be reachable at the proxy target (**127.0.0.1:8080**), so start the backend (and database) first, same as for `npm run dev`.

**One-time browser install** (Chromium):

```bash
cd frontend_app
npm run test:e2e:install
```

**Run E2E:**

```bash
cd frontend_app
npm run test:e2e
```

Useful environment variables:

| Variable | Purpose |
|----------|---------|
| `PLAYWRIGHT_BASE_URL` | App URL (default `http://127.0.0.1:5173`) |
| `PLAYWRIGHT_SKIP_WEBSERVER` | Set to any value to skip Playwright’s Vite `webServer` (use when you already run `npm run dev`) |

After a run, open the HTML report:

```bash
npx playwright show-report
```

(from `frontend_app`, report folder is `playwright-report` per `playwright.config.ts`).

---

## Quick reference

| Goal | Where | Command |
|------|--------|---------|
| Full stack in Docker | repo root | `docker compose up --build` |
| Dev UI + hot reload | `frontend_app` | `npm run dev` |
| API locally | `backend_app` | `go run ./cmd/server` (with `DATABASE_URL`, `ADDR`) |
| Go tests | `backend_app` | `go test ./...` |
| FE unit tests | `frontend_app` | `npm test` |
| FE coverage | `frontend_app` | `npm run test:coverage` |
| FE E2E | `frontend_app` | `npm run test:e2e:install` then `npm run test:e2e` |
