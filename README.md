<h1 align="center">
  <img src="./frontend/public/pingdeck.svg" width="56" alt=""><br>
  Pingdeck
</h1>

<p align="center"><em>A self-hosted status page for tracking website uptime and response times.</em></p>

<p align="center">
  <a href="https://github.com/luciuzed/pingdeck/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/luciuzed/pingdeck/ci.yml?branch=main&amp;style=flat-square&amp;label=CI" alt="CI on main"></a>
  <a href="#installation"><img src="https://img.shields.io/badge/Install-Docker_Compose-386BED?style=flat-square&amp;logo=docker&amp;logoColor=white" alt="Install with Docker Compose"></a>
  <a href="docs/architecture.md"><img src="https://img.shields.io/badge/Guide-Architecture-286B48?style=flat-square" alt="Architecture"></a>
  <a href="CONTRIBUTING.md"><img src="https://img.shields.io/badge/Contribute-Local_setup-386BED?style=flat-square" alt="Contributing to Pingdeck"></a>
</p>

<p align="center">
  <img src="docs/images/status-page.png" width="1200" alt="Pingdeck showing four monitors, 30 days of uptime and average latency with sample data">
</p>

## About Pingdeck

Pingdeck checks public HTTP and HTTPS endpoints and shows the results on a page anyone can read. Each monitor has an expected status code, so a redirect can be the right answer. Open **Manage** with the admin token to add, pause, resume or delete monitors.

### Features

- Track up to 25 monitors at intervals of 30 seconds or longer.
- See the latest result, 30 daily uptime bars and the share of checks that passed over 24 hours, 7 days and 30 days.
- Expand a monitor to see response times over the last day or week. Latency measures time to response headers or an error.
- Leave the page open for automatic updates every 30 seconds. Days without checks stay blank.

Monitor URLs appear in the public status response. Keep tokens and private query parameters out of them.

<br>

## Built with

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169A0?style=for-the-badge&logo=postgresql&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=for-the-badge&logo=typescript&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react&logoColor=61DAFB)
![Vite](https://img.shields.io/badge/Vite-646CFF?style=for-the-badge&logo=vite&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-187DC5?style=for-the-badge&logo=docker&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-326CE5?style=for-the-badge&logo=kubernetes&logoColor=white)

| Layer | Stack |
| --- | --- |
| Frontend | React, TypeScript, Vite, Tailwind CSS, TanStack Query, Recharts |
| Backend | Go, PostgreSQL, pgx, Goose |
| Infrastructure | Docker, nginx, Ansible, K3s, Traefik, cert-manager |
| Delivery | GitHub Actions, Trivy, GHCR, Argo CD, Kustomize, Helm, Sealed Secrets |
| Monitoring | Prometheus, node exporter, Grafana |

<br>

## Installation

Use Docker with Compose. On Windows, start Docker Desktop with Linux containers.

Download [Pingdeck](https://github.com/luciuzed/pingdeck) and open the project folder. Copy `.env.database.example` to `.env.database` and `.env.example` to `.env`. Fill in the blank values.

**`.env.database`**

```env
POSTGRES_PASSWORD=
PINGDECK_PASSWORD=
```

**`.env`**

```env
PGPASSWORD=
ADMIN_TOKEN=
SEED_DEMO=true
RETENTION_DAYS=30
```

Use three different random values. Give `POSTGRES_PASSWORD` to the database administrator. Paste the same application password into `PINGDECK_PASSWORD` and `PGPASSWORD`. Use `ADMIN_TOKEN` for **Manage**. Stick to letters and numbers for all three.

> [!TIP]
> To generate a random password or token with OpenSSL, run this command once for each of the three values. Paste each result after the matching `=`.
>
> ```sh
> openssl rand -hex 32
> ```

Keep both files private and reuse them for updates. The first run adds four sample monitors to an empty database. Three check public websites. Set `SEED_DEMO=false` before starting if you want an empty page.

Build the API and dashboard and start all three services.

```sh
docker compose up -d --build
```

Open [Pingdeck](http://localhost:8080). The API waits for PostgreSQL and applies migrations on startup. Allow a few seconds for the first results. Run `docker compose stop` to stop the services. Your history stays in the `pgdata` volume.

<details>
<summary><strong>Run published images without the source code</strong></summary>

Once both images are available on GitHub Container Registry, save [compose.yml](compose.yml) and [init.sql](init.sql) in a new folder. Create the two settings files shown above in that folder and run the following command.

```sh
docker compose up -d --no-build --pull always
```

</details>

For live frontend updates or a local Go server, see [Run a local workspace](CONTRIBUTING.md#run-a-local-workspace).

<br>

## Your first monitor

1. Open **Manage**, paste `ADMIN_TOKEN` from `.env` and choose **Continue**.
2. Choose **Add monitor**. Enter a name and a public URL such as `https://example.org/`. Leave the interval at 60 seconds and the expected status at 200.
3. Choose **Add monitor**, close the dialog and refresh the status page after a few seconds. Select the monitor name to switch between **24h** and **7d**.

Use **Manage** to pause or resume checks. Deleting a monitor also deletes its history. Choose **Sign out** when you're done.

<br>

## Configuration

The dashboard listens on this computer only. If port 8080 is busy, change `127.0.0.1:8080:8080` to `127.0.0.1:9090:8080` in your Compose file and repeat the start command.

| Setting | Default or purpose |
| --- | --- |
| `POSTGRES_PASSWORD` | Required on first database initialization in `.env.database` |
| `PINGDECK_PASSWORD` | Initial password for the `pingdeck_app` database role |
| `PGPASSWORD` | Same application password in `.env` |
| `ADMIN_TOKEN` | Required for monitor management |
| `SEED_DEMO` | Enabled locally, disabled in the Kubernetes base |
| `RETENTION_DAYS` | 30 by default. Lowering this deletes older checks on cleanup. |
| `PORT` | Go listens on 8080 by default. |
| `DATABASE_URL` | PostgreSQL connection string. Compose supplies the address `db:5432`. |
| `LOG_LEVEL` | API log level, initially `info` |
| `GIT_SHA`, `VITE_REPO_URL` | Optional image build inputs for `/api/version` and the source link |
| `TEST_DATABASE_URL` | Optional connection to a dedicated empty test database |

Editing a password in a file leaves the stored password unchanged. To rotate a database password, change it in PostgreSQL first and update the matching fields before restarting the services.

<details>
<summary><strong>Configuration and image builds</strong></summary>

Build either image separately from the project root.

```sh
docker build -t pingdeck-api ./backend
docker build -t pingdeck-web ./frontend
```

</details>

<br>

## Architecture

![Traefik routes requests to the status page, Go API, Grafana and Argo CD. The API stores checks in PostgreSQL and exposes metrics to Prometheus.](docs/images/architecture.png)

On K3s, Traefik serves the dashboard and API under one hostname. Both Go replicas serve requests, but only the holder of a PostgreSQL advisory lock schedules checks. Grafana queries Prometheus for operational metrics while the status page reads its history from PostgreSQL. The [architecture notes](./docs/architecture.md) cover failover, retention and the limits of a single VPS.

<br>

## Updates and backups

Before updating, back up PostgreSQL from the project folder.

```sh
docker compose exec db pg_dump -U pingdeck -Fc -f /tmp/pingdeck.dump pingdeck
docker compose cp db:/tmp/pingdeck.dump ./pingdeck.dump
```

Keep the dump and both settings files somewhere secure off the server. To update, keep the same folder, settings and volume. Replace the source files and run `docker compose up -d --build` again. For published images, run `docker compose up -d --no-build --pull always`. Open a familiar monitor and check its history.

<details>
<summary><strong>Restore a backup</strong></summary>

Use a folder with a different project name and a fresh volume. Copy the installation files, saved settings and `pingdeck.dump` there. Stop the old services before reusing port 8080.

```sh
docker compose up -d db
docker compose exec db pg_isready -h 127.0.0.1 -U pingdeck
```

Repeat the second command until PostgreSQL reports `accepting connections`. Then restore the dump.

```sh
docker compose cp ./pingdeck.dump db:/tmp/pingdeck.dump
docker compose exec db pg_restore -U pingdeck --exit-on-error -d pingdeck /tmp/pingdeck.dump
```

Start Pingdeck using your [installation method](#installation) and check your monitors. For a dump owned by the database administrator, follow the [upgrade notes](CONTRIBUTING.md#upgrade-an-older-database).

</details>

<br>

## Development and publishing

### Tests

Run these commands from the project root with Go 1.27.5 or newer and Node.js 26.

```sh
go -C backend vet ./...
go -C backend test ./...
npm --prefix frontend ci
npm --prefix frontend run lint
npm --prefix frontend test
npm --prefix frontend run build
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

An application change on `main` runs [CI](./.github/workflows/ci.yml), builds both images and scans each with Trivy. A critical vulnerability with an available fix blocks that image. Once both pushes succeed, [the image workflow](./.github/workflows/images.yml) updates the [production tags](./deploy/k8s/overlays/prod/kustomization.yaml) in one commit. Both packages use the same numbered tag, such as `build-42`. Compose uses `latest`. Argo CD reconciles the cluster from `main`.

The example hosts and disabled application entries keep a fresh checkout from deploying unfinished services. The production resources expect `pingdeck-postgres` with `POSTGRES_PASSWORD`, `pingdeck-api` with `DATABASE_URL` and `ADMIN_TOKEN`, and `grafana-admin` with `admin-user` and `admin-password`. The encrypted files depend on the destination cluster's sealing key.

### DevOps highlights

- [Ansible](./infra/ansible/site.yml) configures key-based SSH, firewall rules, swap, K3s and the Argo CD root application.
- [Network policies](./deploy/k8s/base/network-policies.yaml) restrict incoming traffic to the application, database and challenge solver pods.
- [The backup job](./deploy/k8s/base/backup.yaml) runs at 02:00 UTC and retains seven successful SQL dumps. The data and backup volumes share the same VPS.
- [Four short decisions](./docs/architecture.md#decisions) explain the single-node budget, GitOps, manifest layout and checker design.

### Monitoring

The API exposes `/healthz`, `/readyz` and `/metrics` directly on its own port. When running Go directly, open [the metrics endpoint](http://127.0.0.1:8080/metrics). Compose exposes only the dashboard and public API through nginx. The public ingress only routes `/api` to Go.

Prometheus scrapes both API pods every minute. The [Grafana dashboard](./deploy/monitoring/dashboards/pingdeck.json) shows monitor counts, checks per minute, p95 latency, API traffic and errors, and memory use by pod and node. Grafana requires a login.

<br>

## What I struggled with

- **Handing off checks.** A pooled connection can keep a session lock after the caller closes it. I tied writes to the lock holder, discarded that session on exit and tested takeover with a second connection.
- **Counting days.** A rolling 720-hour window can touch 31 UTC dates. I kept the full window for the percentage and limited the bars to today and the preceding 29 dates.
- **Pausing a slow monitor.** A request can finish between a pause and the next scheduler refresh. I made the database check that the monitor is still active when it saves the result.
- **Keeping deployment diffs small.** Rewriting the overlay with a YAML formatter removed blank lines. I check for both tag lines and update them together so the rest of the file stays identical.

<br>

## What I'd do better next time

I'd test recovery from a lost VPS earlier. A successful backup job tells me the dump was written, but losing the disk would still take both copies. I'd also load-test a mix of slow and fast targets before deciding whether to give the checker its own worker.

<br>

## Roadmap

- Copy encrypted backups off the VPS and run scheduled restore tests.
- Add alerts for a missing checker or a failed backup.
- Replace the shared admin token with individual accounts for teams.

<br>

## Contributing

See [Contributing to Pingdeck](CONTRIBUTING.md) for the development setup, test commands and tips for reporting a bug.

## License

[Third-party notices](NOTICE.txt)
