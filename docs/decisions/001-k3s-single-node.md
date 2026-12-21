# 001. Run K3s on one VPS

## Context

The target is a single Ubuntu VPS with two vCPUs and 2 GB of RAM. Pingdeck needs a public endpoint, persistent storage, scheduled backups and a way to replace an API process while it serves traffic. The project also needs to exercise a real Kubernetes deployment.

## Decision

Run [K3s](../../infra/ansible/roles/k3s/tasks/main.yml) with its bundled Traefik and local storage provisioner. Ansible configures 2 GiB of swap, reserves capacity for the system and disables metrics-server. Argo CD runs without Dex, notifications or the ApplicationSet controller. Prometheus keeps a short history.

Compose remains the easiest way to run the app locally. Using it on the VPS would save memory but leave out the Kubernetes rollout and reconciliation paths. A managed control plane would remove some maintenance work while adding a second infrastructure bill.

## Consequences

Two API pods can overlap during a rollout. A reboot still takes the whole installation offline, and both PostgreSQL volumes share a disk failure domain. Swap gives the host room during spikes. The 2 GB target still needs to be tested under load.

If recovery time becomes important, the first improvement is an independently stored backup with a timed restore. A second API node alone would leave the database tied to the original machine.
