# 003. Use Kustomize for Pingdeck and Helm for dependencies

## Context

The API, web server, database and backup schedule have one production configuration. Most changes affect an image tag, a hostname or a credential reference. Third-party controllers have their own release cycles and many related resources.

## Decision

Keep ordinary Kubernetes resources in the [base](../../deploy/k8s/base/kustomization.yaml). The [production overlay](../../deploy/k8s/overlays/prod/kustomization.yaml) sets image references, patches the ingress host and includes the operator's sealed resources. CI renders the base and overlay independently.

Use pinned upstream charts for dependencies. For example, the [Grafana application](../../deploy/argocd/apps/grafana.yaml) combines the chart with values from this repository. Kustomize packages the dashboard JSON into the ConfigMap that Grafana reads.

## Consequences

A production update has a small diff. The application manifests stay readable without evaluating chart templates. Maintaining a Pingdeck chart would add a second configuration interface for a single deployment.

Operators still need to understand both tools. A chart upgrade can rename values, labels or ports even when the rendered resources pass schema validation. The Prometheus network policy and Grafana data source depend on those details.
