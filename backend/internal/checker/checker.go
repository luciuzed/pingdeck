package checker

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"pingdeck/internal/metrics"
	"pingdeck/internal/store"
)

const refreshInterval = 5 * time.Second

func Run(ctx context.Context, db *store.Store, port string, retentionDays int) {
	client := newClient()
	defer client.CloseIdleConnections()

	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, refreshInterval)
		leader, err := db.TryLeader(attempt)
		cancel()

		if leader != nil {
			slog.Info("running monitor checks")
			s := newScheduler(client, port)
			err = s.run(ctx, leader, retentionDays)
			leader.Close()
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("checker will retry", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(refreshInterval):
		}
	}
}

type scheduler struct {
	publicClient *http.Client
	localClient  *http.Client
	healthURL    string
	results      chan store.Check
	active       map[int64]worker
	workers      sync.WaitGroup
}

type worker struct {
	target store.Target
	cancel context.CancelFunc
}

func (w worker) matches(target store.Target) bool {
	return w.target.Interval == target.Interval &&
		w.target.URL == target.URL &&
		w.target.Expected == target.Expected
}

func newScheduler(client *http.Client, port string) *scheduler {
	return &scheduler{
		publicClient: client,
		healthURL:    "http://127.0.0.1:" + port + "/healthz",
		localClient: &http.Client{
			Transport:     &http.Transport{DisableKeepAlives: true},
			Timeout:       client.Timeout,
			CheckRedirect: client.CheckRedirect,
		},
		results: make(chan store.Check),
		active:  make(map[int64]worker),
	}
}

func (s *scheduler) run(ctx context.Context, leader *store.Leader, retentionDays int) error {
	ctx, cancel := context.WithCancel(ctx)
	defer func() {
		cancel()
		s.workers.Wait()
		for id := range s.active {
			metrics.Forget(id)
		}
	}()

	prune(ctx, leader, retentionDays)
	pruneTicker := time.NewTicker(time.Hour)
	defer pruneTicker.Stop()

	if err := s.refresh(ctx, leader); err != nil {
		return err
	}
	refreshTicker := time.NewTicker(refreshInterval)
	defer refreshTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-pruneTicker.C:
			prune(ctx, leader, retentionDays)
		case <-refreshTicker.C:
			if err := s.refresh(ctx, leader); err != nil {
				return err
			}
		case result := <-s.results:
			if err := saveResult(ctx, leader, result); err != nil {
				return err
			}
		}
	}
}

func saveResult(ctx context.Context, leader *store.Leader, result store.Check) error {
	ctx, cancel := context.WithTimeout(ctx, refreshInterval)
	defer cancel()

	saved, err := leader.Record(ctx, result)
	if err != nil {
		return fmt.Errorf("record check: %w", err)
	}
	if saved {
		metrics.Check(result.MonitorID, result.OK, result.LatencyMS)
	}
	return nil
}

func prune(ctx context.Context, leader *store.Leader, days int) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	count, err := leader.Prune(ctx, days)
	if err != nil {
		slog.Warn("could not prune checks", "error", err)
	} else if count > 0 {
		slog.Info("pruned old checks", "count", count)
	}
}

func (s *scheduler) refresh(ctx context.Context, leader *store.Leader) error {
	// The query also checks that the session holding the lock is alive.
	query, cancel := context.WithTimeout(ctx, refreshInterval)
	defer cancel()
	targets, err := leader.Targets(query)
	if err != nil {
		return fmt.Errorf("load targets: %w", err)
	}
	s.syncTargets(ctx, targets)
	return nil
}

func (s *scheduler) syncTargets(ctx context.Context, targets []store.Target) {
	// Workers left in active after the loop belong to paused or deleted monitors.
	next := make(map[int64]worker, len(targets))
	for _, target := range targets {
		current, running := s.active[target.ID]
		delete(s.active, target.ID)

		if running && current.matches(target) {
			next[target.ID] = current
			continue
		}

		if running {
			current.cancel()
		}
		if target.LastOK != nil {
			metrics.SetStatus(target.ID, *target.LastOK)
		}
		next[target.ID] = s.startWorker(ctx, target)
	}

	for id, old := range s.active {
		old.cancel()
		metrics.Forget(id)
	}
	s.active = next
}

func (s *scheduler) startWorker(ctx context.Context, target store.Target) worker {
	child, cancel := context.WithCancel(ctx)
	client := s.publicClient
	// Only the built-in demo can bypass the public address check.
	// Keep the relative URL on the worker so it matches the next refresh.
	probeTarget := target
	if target.URL == "/healthz" {
		probeTarget.URL = s.healthURL
		client = s.localClient
	}
	s.workers.Go(func() {
		monitor(child, client, probeTarget, s.results)
	})
	return worker{target: target, cancel: cancel}
}

func monitor(ctx context.Context, client *http.Client, target store.Target, results chan<- store.Check) {
	// After a restart, wait out the rest of the previous check's interval.
	select {
	case <-ctx.Done():
		return
	case <-time.After(target.DueIn):
	}

	ticker := time.NewTicker(target.Interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		result := probe(ctx, client, target)
		select {
		case <-ctx.Done():
			return
		case results <- result:
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func probe(ctx context.Context, client *http.Client, target store.Target) store.Check {
	result := store.Check{MonitorID: target.ID}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
	if err != nil {
		result.Error = "invalid monitor URL"
		return result
	}

	start := time.Now()
	resp, err := client.Do(req)
	result.LatencyMS = int(time.Since(start).Milliseconds())
	if err != nil {
		result.Error = err.Error()
		return result
	}

	// Small responses can reuse the connection without downloading a whole page.
	_, _ = io.CopyN(io.Discard, resp.Body, 4096)
	_ = resp.Body.Close()

	status := resp.StatusCode
	result.StatusCode = &status
	result.OK = status == target.Expected
	if !result.OK {
		result.Error = fmt.Sprintf("expected HTTP %d, got %d", target.Expected, status)
	}
	return result
}
