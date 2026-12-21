# How Pingdeck works

I designed [Pingdeck](../README.md) to run on one VPS with two CPUs and 2 GB of RAM. I wanted to be able to restart the API during a deployment without taking the status page down or checking every site twice. That's why there are two API pods and only one active checker.

## What happens when you open the status page?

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

[Traefik](../deploy/k8s/base/ingress.yaml) sends `/` to nginx for the React app and `/api` to either Go pod. Both pods read from the same PostgreSQL database. Locally, [nginx](../frontend/nginx.conf) handles both routes.

The browser asks for `/api/status` every 30 seconds. Expanding a monitor fetches its latency history. You can refresh the page as often as you like without sending a single extra request to the site you're monitoring.

## Who runs the checks?

Both API pods try to take the same [PostgreSQL advisory lock](../backend/internal/store/leader.go). The pod that gets it runs the [checker](../backend/internal/checker/checker.go). The other keeps serving requests and tries again every five seconds.

The detail that matters here is the database connection. The checker uses the same connection to hold the lock and save results. If that connection breaks, the old checker loses its ability to write. Once PostgreSQL releases the lock, the other pod can take over.

Say a site gets checked once a minute and the checker restarts 40 seconds after the last result. The new checker reads that timestamp and waits out the remaining 20 seconds. If the check is already overdue, it runs right away.

The checker reloads the monitor list every five seconds. Each monitor runs on its own schedule and gets ten seconds to respond. Pingdeck measures the time until it receives the response headers or hits an error. It checks the first HTTP status code, so you can monitor a redirect by setting the expected code to `301`. If you pause or delete a monitor while a request is in flight, the database checks that it's still active before saving the result.

## How to read the history

[Uptime](../backend/internal/store/checks.go) is the percentage of recorded checks that passed. If Pingdeck goes offline for an hour, there's no way to tell from its own data whether your site was up during that hour. The gap contributes nothing to the percentage. A whole day without checks leaves an empty bar.

The 30 bars cover UTC calendar dates, including today. The rolling percentage covers the last 720 hours. At noon UTC, that window reaches back to noon on a date just outside the chart. That's why averaging the visible bars can give you a different answer, especially when some days have more checks than others.

The latency chart groups readings into five-minute averages for the day view and 35-minute averages for the week view.

## How a change reaches the server

```mermaid
flowchart LR
    src[App change on main] --> ci[CI checks]
    ci --> build[Build and scan both images]
    build --> registry[GHCR]
    registry -->|Both pushes succeeded| prod[Production tags on main]
    prod -->|Read by| argo[Argo CD]
    argo -->|Sync| k3s[K3s]
    k3s -->|Pull images| registry
```

[Ansible](../infra/ansible/site.yml) sets up Ubuntu, installs K3s and Argo CD, and registers the [root application](../deploy/argocd/root.yaml). On a fresh install, only the infrastructure apps are enabled. That gives the cluster time to bring up cert-manager and Sealed Secrets before Pingdeck and Grafana need certificates and credentials.

After that, a deployment starts with a change to `backend/` or `frontend/` on `main`. Once [CI](../.github/workflows/ci.yml) passes, the [image workflow](../.github/workflows/images.yml) builds both images, scans each with Trivy and pushes passing images to GitHub Container Registry.

What if the API image makes it to the registry but the web image fails its scan? Production stays on the previous pair. The workflow only updates the [production overlay](../deploy/k8s/overlays/prod/kustomization.yaml) once both pushes succeed, and only if nobody has pushed a newer commit to `main` in the meantime.

Argo CD picks up that commit from inside the cluster, so the GitHub runner never needs cluster credentials. Both tags change in one commit, but Kubernetes rolls out the two Deployments independently. A new frontend can briefly talk to an older API.

## What stays private

Traefik handles HTTPS for the status page, Grafana and Argo CD on separate hostnames. PostgreSQL and Prometheus have no public routes. The [network policies](../deploy/k8s/base/network-policies.yaml) block incoming connections to Pingdeck pods by default, with exceptions for web and API traffic, database access, metrics collection and certificate validation.

Prometheus discovers annotated API pods in the Pingdeck namespace and scrapes each one every minute. Node exporter supplies host memory figures. Grafana loads its [dashboard](../deploy/monitoring/dashboards/pingdeck.json) from a ConfigMap, so replacing the Grafana pod brings back the dashboard even though its local settings are temporary.

## What happens if the VPS fails?

Both API pods, the checker and the monitoring stack go down together. That's the biggest limitation of running everything on one machine.

PostgreSQL keeps monitors and check results on a 5 GiB volume. The checker removes expired results when it takes over and once an hour after that. Prometheus has a separate 2 GiB volume and keeps up to three days of metrics with a 1 GB retention target. That's how the status page can show 30 days of history even when Grafana only has a few days of data.

At 02:00 UTC the [backup job](../deploy/k8s/base/backup.sh) writes a compressed SQL dump to another 2 GiB volume and keeps the seven newest successful dumps. That helps if I need to undo a bad database change. If the disk itself fails, those dumps go with it. Recovery on a new server needs a copy stored elsewhere, plus the original Sealed Secrets key or freshly sealed credentials.

## Decisions

- [001 · One K3s node](decisions/001-k3s-single-node.md)
- [002 · Deployment through Argo CD](decisions/002-gitops-with-argocd.md)
- [003 · Kustomize and Helm](decisions/003-kustomize-and-helm.md)
- [004 · Checker leadership](decisions/004-checker-in-api.md)
