# 002. Let Argo CD deploy the production overlay

## Context

A successful build produces a web image and an API image. An operator needs to identify the pair running in production and roll it back without rebuilding either image. The Kubernetes API is closed to the public internet.

## Decision

[GitHub Actions](../../.github/workflows/images.yml) publishes both images to GHCR. Once both jobs succeed, a separate job updates the two tags in the [production overlay](../../deploy/k8s/overlays/prod/kustomization.yaml). GitHub accepts the update only if the build's source commit is still at the tip of `main`. The bot commit carries `[skip ci]` and touches no application paths.

[Argo CD](../../deploy/argocd/root.yaml) runs in the cluster and reconciles that file. A direct deployment from CI would avoid the extra commit but require the runner to reach Kubernetes and hold credentials for it.

## Consequences

The deployment commit records both tags. Reverting it restores the previous desired images if those tags still exist and the database schema remains compatible. An emergency edit to a managed Deployment can be undone by self-healing.

The bot needs permission to update `main`. Branch rules can block it, and a newer commit can invalidate an otherwise successful build. Image publication and a healthy rollout are separate checkpoints.
