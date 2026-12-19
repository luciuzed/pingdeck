<h1 align="center">
  <img src="./frontend/public/pingdeck.svg" width="56" alt=""><br>
  Pingdeck
</h1>

<p align="center"><em>A self-hosted status page for tracking website uptime and response times.</em></p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/React-20232A?style=flat-square&amp;logo=react&amp;logoColor=61DAFB" alt="React">
  <img src="https://img.shields.io/badge/PostgreSQL-4169A1?style=flat-square&amp;logo=postgresql&amp;logoColor=white" alt="PostgreSQL">
</p>

## About Pingdeck

Pingdeck checks each website against the HTTP status code you expect. The public page shows the latest result, 30 days of uptime history and response times over the past day or week. Open **Manage** with an admin token to add, pause, resume or delete monitors.

The Go API runs the checks and stores results in PostgreSQL. If several API instances share a database, a PostgreSQL advisory lock lets one instance run the scheduler at a time.

## Getting started on Windows

Start Docker Desktop with Linux containers, then open PowerShell in the project root. Docker Compose can run the entire app. For local code changes, you can also run the API and frontend from source.

On the first run, create a private `.env` with two random credentials. Keep this file for future runs. PostgreSQL uses the password when it first creates the database.

```powershell
if (Test-Path .env) {
    Write-Host "Keeping the existing .env"
} else {
    $password = [guid]::NewGuid().ToString('N')
    $token = [guid]::NewGuid().ToString('N')
    (Get-Content .env.example) -replace '^POSTGRES_PASSWORD=$', "POSTGRES_PASSWORD=$password" -replace '^ADMIN_TOKEN=$', "ADMIN_TOKEN=$token" |
        Set-Content .env -Encoding ascii
}
```

### Run with Docker Compose

```powershell
docker compose up --build
```

Open [http://localhost:8080](http://localhost:8080). If port 8080 is busy, set `WEB_PORT=18080` in `.env` and open [http://localhost:18080](http://localhost:18080). For **Manage**, use the value of `ADMIN_TOKEN` in `.env`.

Compose waits for PostgreSQL and the API to pass their health checks before starting nginx. Only nginx publishes a port. It serves the dashboard and forwards requests under `/api/` to the API.

Press Ctrl+C and run `docker compose down` to remove the containers. The `pgdata` volume keeps your history between runs. The source setup uses a separate database.

### Run from source

Install Go 1.27.5 or later, Node.js with npm and GNU Make. Install frontend dependencies and start the app.

```powershell
npm.cmd --prefix frontend ci
make up
```

Open the **Local** URL printed by Vite, usually [http://127.0.0.1:5173](http://127.0.0.1:5173). Vite forwards `/api` to the Go server on port 8081. For **Manage**, use the value of `ADMIN_TOKEN` in `.env`.

Press Ctrl+C to stop the API and Vite, then run `make down` to stop PostgreSQL. The Docker volume `pingdeck-dev-data` keeps your monitors and history. On later runs, start with `make up`.

### Configuration

Compose and Make read `.env` from the project root. Use unquoted values and URL-safe credentials. Restart the app after changes.

| Variable | Purpose |
| --- | --- |
| `WEB_PORT` | Local dashboard port for Compose, defaults to 8080 |
| `PORT` | Go API port and Vite proxy destination when running from source |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Credentials and database name for the first PostgreSQL startup |
| `DATABASE_URL` | Source connection string on port 55439. Compose builds its own using the PostgreSQL settings and `db:5432` |
| `ADMIN_TOKEN` | Private token for managing monitors |
| `SEED_DEMO` | Set to `false` before first startup to skip the sample monitors and their outbound requests |
| `RETENTION_DAYS` | How long to keep check results, initially 30 days |
| `LOG_LEVEL` | API log level, initially `info` |

### Build individual images

```powershell
docker build -t pingdeck-api ./backend
docker build -t pingdeck-web ./frontend
```

The API accepts a `GIT_SHA` build argument for `/api/version`. The web image accepts `VITE_REPO_URL` for the dashboard's source link.

### Development from source

For separate terminals, run `make db` once, then `make api` and `make web` in their own windows. The API applies database migrations at startup. Use this workflow or `make up` once per session.

```powershell
make test
make lint
npm.cmd --prefix frontend run build
```

Database integration tests run only when `TEST_DATABASE_URL` points to a dedicated empty test database. Keep it separate from the database used by the app.

The API exposes [health](http://127.0.0.1:8081/healthz), [database readiness](http://127.0.0.1:8081/readyz) and [Prometheus metrics](http://127.0.0.1:8081/metrics).

## Built With

| Directory | Stack |
| --- | --- |
| [backend](./backend) | Go, PostgreSQL, pgx, Goose |
| [frontend](./frontend) | React, TypeScript, Vite, Tailwind CSS, TanStack Query, Recharts |
