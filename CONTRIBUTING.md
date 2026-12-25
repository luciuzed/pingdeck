# Contributing to Pingdeck

## Run a local workspace

For the full stack, start Docker with Linux containers and open a terminal in the project root. Copy `.env.example` to `.env` and `.env.database.example` to `.env.database`. Choose separate random values for `POSTGRES_PASSWORD`, `PINGDECK_PASSWORD` and `ADMIN_TOKEN`. Set `PGPASSWORD` to the same value as `PINGDECK_PASSWORD`.

```sh
docker compose up -d --build
```

Open [localhost:8080](http://localhost:8080). Run `docker compose stop` when you're done.

### Frontend

With Node.js 26 installed, start Vite alongside the stack for live updates.

```sh
npm --prefix frontend ci
npm --prefix frontend run dev
```

Open the local address Vite prints. It proxies `/api` to port 8080. On Windows, use `npm.cmd` if PowerShell blocks npm scripts.

### Backend

To run Go directly, stop Compose to free port 8080. Use Go 1.27.5 or newer and a separate PostgreSQL 19 database owned by a development role. Set `DATABASE_URL` and `ADMIN_TOKEN` in your shell. The Go binary reads the environment directly. This PowerShell example assumes that the role `pingdeck_app` owns a local database named `pingdeck_dev`.

```powershell
$env:DATABASE_URL = 'postgres://pingdeck_app@127.0.0.1/pingdeck_dev?sslmode=disable'
$env:PGPASSWORD = Read-Host 'Development database password' -MaskInput
$env:ADMIN_TOKEN = Read-Host 'Development admin token' -MaskInput
go -C backend run ./cmd/pingdeck
```

Use PowerShell 7.1 or later for `-MaskInput`. Go applies migrations at startup. You can use the same Vite command with this server.

## Find the code

- [backend/cmd/pingdeck](backend/cmd/pingdeck) starts the API, applies migrations and shuts down the checker.
- [backend/internal](backend/internal) contains the HTTP handlers, scheduler, address checks, metrics and PostgreSQL queries. Add new migrations in [store/migrations](backend/internal/store/migrations). Keep released migrations intact.
- [frontend/src](frontend/src) contains the status page, latency chart, management dialog and API client.
- [deploy](deploy) contains the cluster resources and monitoring configuration. [infra/ansible](infra/ansible) provisions the host. Read the [architecture notes](docs/architecture.md) before changing deployment behavior.

## Check your changes

Run these commands from the project root.

```sh
go -C backend vet ./...
go -C backend test ./...
npm --prefix frontend ci
npm --prefix frontend run lint
npm --prefix frontend test
npm --prefix frontend run build
```

For the integration tests, set `TEST_DATABASE_URL` to a dedicated empty PostgreSQL database and repeat the Go tests. Keep it separate from your development database.

Check the dashboard at desktop and phone widths. Try a wrong token first, then add a public URL you control. Refresh, open both latency ranges and use the arrow keys on the history bars. Pause the monitor, reload, resume it and delete it. Sign out and confirm the status page still works. Keep credentials out of URLs and screenshots.

For a packaging change, run `docker compose up -d --build` in a fresh copy with both settings files. Recreate the containers with the same volume and confirm the monitor history survives.

## Upgrade an older database

If the database administrator owns your existing tables, restore them under `pingdeck_app` in a fresh volume. Keep the original volume, settings and dump until you've verified the new copy.

Back up the running database in the old project folder.

```sh
docker compose exec db pg_dump -U pingdeck -Fc -f /tmp/pingdeck.dump pingdeck
docker compose cp db:/tmp/pingdeck.dump ./pingdeck.dump
docker compose stop
```

Prepare the updated source and settings in a folder with a different project name. Copy `pingdeck.dump` there and start the database.

```sh
docker compose up -d db
docker compose exec db pg_isready -h 127.0.0.1 -U pingdeck
```

Repeat the second command until PostgreSQL reports `accepting connections`. Then restore the dump.

```sh
docker compose cp ./pingdeck.dump db:/tmp/pingdeck.dump
docker compose exec db pg_restore -U pingdeck --no-owner --no-acl --role=pingdeck_app --exit-on-error -d pingdeck /tmp/pingdeck.dump
docker compose up -d --build
```

Open the dashboard, check a known monitor and its history, and confirm that pause and resume work.

## Report a bug or open a pull request

Include the installation method, operating system, steps to reproduce, expected result and what happened. Remove tokens, connection strings and private URLs. For a pull request, describe one change and the checks you ran. Include screenshots for visible changes and any upgrade steps for storage changes.
