# 004. Run the checker inside the API

## Context

Two API replicas serve reads, but scheduling every monitor in both would double the outbound requests and distort the history. At the current 25-monitor limit a separate queue and worker would add another workload to the same small machine.

## Decision

Each replica tries to acquire one [PostgreSQL advisory lock](../../backend/internal/store/leader.go). The winner uses that same session to refresh targets and persist results. The other replica keeps serving HTTP and retries every five seconds.

On shutdown the leader discards its database session. Returning it to the pool could leave the session holding the lock. The [successor](../../backend/internal/checker/checker.go) accounts for time since the most recent saved result before sending its first request.

## Consequences

This reuses the database that already owns the schedule and history. The [integration test](../../backend/internal/store/checks_test.go) covers lock contention, takeover and the remaining interval. A network failure can still interrupt a check between sending the request and saving its result. The lock gives one writer, with no guarantee of exactly one outbound request.

Checks share CPU, memory and a restart schedule with the API. If slow targets start to affect API latency, move the checker loop to its own Deployment, remove it from the API startup path and keep the same lock for overlapping worker rollouts.
