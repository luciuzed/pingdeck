<h1 align="center">
  <img src="./frontend/public/pingdeck.svg" width="56" alt=""><br>
  Pingdeck
</h1>

<p align="center"><em>A self-hosted status page for tracking website uptime and response times.</em></p>

<p align="center">
  <a href="https://github.com/luciuzed/pingdeck/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/luciuzed/pingdeck/ci.yml?branch=main&amp;style=flat-square&amp;label=CI" alt="CI on main"></a>
  <a href="#install-with-docker-compose"><img src="https://img.shields.io/badge/Install-Docker_Compose-386BED?style=flat-square" alt="Install with Docker Compose"></a>
  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/React-20232A?style=flat-square&amp;logo=react&amp;logoColor=61DAFB" alt="React">
  <a href="./docs/architecture.md"><img src="https://img.shields.io/badge/Kubernetes-326CE5?style=flat-square&amp;logo=kubernetes&amp;logoColor=white" alt="Kubernetes architecture"></a>
</p>

<p align="center"><a href="#install-with-docker-compose">Run the demo locally</a> · <a href="./docs/architecture.md">Architecture</a> · <a href="./docs/architecture.md#decisions">Design decisions</a></p>

<!--
<p align="center"><img src="docs/images/status-page.png" width="1200" alt="Pingdeck status page with daily uptime and a latency chart"></p>
-->

## About Pingdeck

Pingdeck checks public HTTP and HTTPS endpoints and shows the results on a page anyone can read. Each monitor has an expected status code, so a redirect can be the right answer. Open **Manage** with the admin token to add, pause, resume or delete monitors.

### Features

- Track up to 25 monitors at intervals of 30 seconds or longer.
- See the latest result, 30 daily uptime bars and the share of checks that passed over 24 hours, 7 days and 30 days.
- Expand a monitor to see response times over the last day or week. Latency measures time to response headers or an error.
- Leave the page open for automatic updates every 30 seconds. Days without checks stay blank.

Monitor URLs appear in the public status response. Keep tokens and private query parameters out of them.

## Install with Docker Compose

On Windows, start Docker Desktop with Linux containers. Clone [Pingdeck](https://github.com/luciuzed/pingdeck) or download and extract the source, then open PowerShell in the folder containing [docker-compose.yml](./docker-compose.yml).

<details open>
<summary><strong>Run Pingdeck locally</strong></summary>

Create `.env` from [the example](./.env.example) once. This fills in two separate random credentials and leaves an existing file alone.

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

The first run adds four sample monitors to an empty database. Three check public websites. Set `SEED_DEMO=false` before starting if you want an empty page.

```powershell
docker compose up --build
```

Open [localhost:8080](http://localhost:8080) and allow a few seconds for the first results. Use `ADMIN_TOKEN` from `.env` for **Manage**. If the port is busy, change `WEB_PORT` in `.env` and restart Compose.

Press Ctrl+C, then run `docker compose down`. The `pgdata` volume keeps your history. Keep the original database password with that volume.

</details>

<details>
<summary><strong>Run from source on Windows</strong></summary>

Keep Docker Desktop running for PostgreSQL. Install Go 1.27.5 or newer, Node.js with npm (CI uses Node 26) and GNU Make. Use the same `.env` as above.

```powershell
npm.cmd --prefix frontend ci
make up
```

This starts PostgreSQL on `127.0.0.1:55439` in a separate development volume, runs the API on port 8081 and starts Vite. Open the **Local** address Vite prints, usually [127.0.0.1:5173](http://127.0.0.1:5173). The API applies migrations at startup. Vite proxies `/api` to Go.

For separate terminals, start `make db` once, then run `make api` and `make web` in their own windows. To stop, press Ctrl+C in the running terminals and use `make down` to stop the database.

</details>

<details>
<summary><strong>Configuration and image builds</strong></summary>

Compose and Make read `.env` from the project root. Use unquoted values and URL-safe credentials.

| Setting | Default or purpose |
| --- | --- |
| `WEB_PORT` | Compose dashboard port, 8080 |
| `PORT` | Source API port, 8081. The container uses 8080 internally. |
| `POSTGRES_USER`, `POSTGRES_DB` | Both default to `pingdeck` |
| `POSTGRES_PASSWORD` | Required on first database initialization |
| `DATABASE_URL` | Make expands the local connection string. Compose uses `db:5432`. |
| `ADMIN_TOKEN` | Required for monitor management |
| `SEED_DEMO` | Enabled locally, disabled in the Kubernetes base |
| `RETENTION_DAYS` | 30 by default. Lowering this deletes older checks on cleanup. |
| `LOG_LEVEL` | API log level, initially `info` |
| `GIT_SHA`, `VITE_REPO_URL` | Optional image build inputs for `/api/version` and the source link |
| `TEST_DATABASE_URL` | Optional connection to a dedicated empty test database |

Build either image separately from the project root.

```powershell
docker build -t pingdeck-api ./backend
docker build -t pingdeck-web ./frontend
```

</details>

## Architecture

```mermaid
flowchart TD
    browser[Browser] -->|HTTPS| edge[Traefik]
    edge -->|/| web[nginx + React]
    edge -->|/api| api[Go API · 2 replicas]
    api -->|Checks and history| db[(PostgreSQL)]
    api -->|Leader only| sites[Monitored sites]
    backup[Backup CronJob] -->|pg_dump| db
    backup --> dumps[(Backup volume)]
    edge -->|Grafana host| grafana[Grafana]
    grafana -->|PromQL| prom[Prometheus]
    prom -->|/metrics| api
    prom --> node[Node exporter]
    edge -->|Argo CD host| argo[Argo CD]
```

On K3s, Traefik serves the dashboard and API under one hostname. Both Go replicas serve requests, but only the holder of a PostgreSQL advisory lock schedules checks. Grafana queries Prometheus for operational metrics while the status page reads its history from PostgreSQL. The [architecture notes](./docs/architecture.md) cover failover, retention and the limits of a single VPS.

## Built With

| Layer | Stack |
| --- | --- |
| Frontend | React, TypeScript, Vite, Tailwind CSS, TanStack Query, Recharts |
| Backend | Go, PostgreSQL, pgx, Goose |
| Infrastructure | Docker, nginx, Ansible, K3s, Traefik, cert-manager |
| Delivery | GitHub Actions, Trivy, GHCR, Argo CD, Kustomize, Helm, Sealed Secrets |
| Monitoring | Prometheus, node exporter, Grafana |

## Development and publishing

### Tests

Run these from the project root after installing the source dependencies.

```powershell
make test
make lint
npm.cmd --prefix frontend run build
```

The PostgreSQL integration test runs when `TEST_DATABASE_URL` is set. Use a dedicated empty database. CI supplies its own PostgreSQL instance.

### Project structure

```text
backend/           Go API, scheduler, database migrations and metrics
frontend/          React status page and nginx configuration
deploy/k8s/        Shared manifests and production overlay
deploy/argocd/     Root application, child applications and Argo CD settings
deploy/cluster/    Certificate issuers, controllers and Traefik settings
deploy/monitoring/ Chart values and dashboard JSON
infra/ansible/     Ubuntu provisioning and cluster bootstrap
.github/workflows/ Checks, image publication and tag updates
docs/              Architecture and decision records
```

### Deployment

An application change on `main` runs [CI](./.github/workflows/ci.yml), builds both images and scans each with Trivy. A critical vulnerability with an available fix blocks that image. Once both pushes succeed, [the image workflow](./.github/workflows/images.yml) updates the [production tags](./deploy/k8s/overlays/prod/kustomization.yaml) in one commit. Argo CD reconciles the cluster from `main`.

The example hosts and disabled application entries keep a fresh checkout from deploying unfinished services. The production resources expect `pingdeck-postgres` with `POSTGRES_PASSWORD`, `pingdeck-api` with `DATABASE_URL` and `ADMIN_TOKEN`, and `grafana-admin` with `admin-user` and `admin-password`. The encrypted files depend on the destination cluster's sealing key.

### DevOps highlights

- [Ansible](./infra/ansible/site.yml) configures key-based SSH, firewall rules, swap, K3s and the Argo CD root application.
- [Network policies](./deploy/k8s/base/network-policies.yaml) restrict incoming traffic to the application, database and challenge solver pods.
- [The backup job](./deploy/k8s/base/backup.yaml) runs at 02:00 UTC and retains seven successful SQL dumps. The data and backup volumes share the same VPS.
- [Four short decisions](./docs/architecture.md#decisions) explain the single-node budget, GitOps, manifest layout and checker design.

### Monitoring

The API exposes `/healthz`, `/readyz` and `/metrics` directly on its own port. With the source setup, open [the metrics endpoint](http://127.0.0.1:8081/metrics). The public ingress only routes `/api` to Go.

Prometheus scrapes both API pods every minute. The [Grafana dashboard](./deploy/monitoring/dashboards/pingdeck.json) shows monitor counts, checks per minute, p95 latency, API traffic and errors, and memory use by pod and node. Grafana requires a login.

<!--
<p align="center"><img src="docs/images/grafana.png" width="1200" alt="Grafana showing check results, latency, API traffic and memory"></p>
-->

## What I struggled with

- **Handing off checks.** A pooled connection can keep a session lock after the caller closes it. I tied writes to the lock holder, discarded that session on exit and tested takeover with a second connection.
- **Counting days.** A rolling 720-hour window can touch 31 UTC dates. I kept the full window for the percentage and limited the bars to today and the preceding 29 dates.
- **Pausing a slow monitor.** A request can finish between a pause and the next scheduler refresh. I made the database check that the monitor is still active when it saves the result.
- **Keeping deployment diffs small.** Rewriting the overlay with a YAML formatter removed blank lines. I used the parser to find the two tag lines and verified that the rest of the file stayed identical.

## What I'd do better next time

I'd test recovery from a lost VPS earlier. A successful backup job tells me the dump was written, but losing the disk would still take both copies. I'd also load-test a mix of slow and fast targets before deciding whether to give the checker its own worker.

## Roadmap

- Copy encrypted backups off the VPS and run scheduled restore tests.
- Add alerts for a missing checker or a failed backup.
- Replace the shared admin token with individual accounts for teams.
