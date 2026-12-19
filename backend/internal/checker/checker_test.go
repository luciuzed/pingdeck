package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pingdeck/internal/store"
)

func TestProbe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/", http.StatusMovedPermanently)
		case "/slow":
			<-r.Context().Done()
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()

	// Only this test client can reach the local test server.
	client := server.Client()
	client.CheckRedirect = newClient().CheckRedirect
	client.Timeout = time.Second

	for _, tc := range []struct {
		name     string
		path     string
		expected int
		status   int
		ok       bool
	}{
		{"match", "/", 204, 204, true},
		{"unexpected status", "/", 200, 204, false},
		{"redirect", "/redirect", 301, 301, true},
		{"timeout", "/slow", 200, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := store.Target{ID: 5, URL: server.URL + tc.path, Expected: tc.expected}
			got := probe(t.Context(), client, target)
			if got.MonitorID != target.ID || got.OK != tc.ok || (got.Error == "") != tc.ok {
				t.Fatalf("unexpected result: %+v", got)
			}
			if tc.status == 0 {
				if got.StatusCode != nil {
					t.Fatal("request timed out but returned a status")
				}
				return
			}
			if got.StatusCode == nil || *got.StatusCode != tc.status {
				t.Fatalf("expected status %d, got %+v", tc.status, got)
			}
		})
	}
}

func TestScheduleChanges(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	s := scheduler{
		client:  newClient(),
		active:  make(map[int64]worker),
		results: make(chan store.Check),
	}
	defer func() {
		cancel()
		s.workers.Wait()
		s.client.CloseIdleConnections()
	}()

	target := store.Target{ID: 7, URL: "http://127.0.0.1", Interval: time.Hour}
	waitForCheck := func() {
		t.Helper()
		select {
		case result := <-s.results:
			if result.MonitorID != target.ID || result.Error == "" {
				t.Fatalf("expected blocked request, got %+v", result)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no check received")
		}
	}

	s.syncTargets(ctx, []store.Target{target})
	waitForCheck()

	target.DueIn = time.Minute
	s.syncTargets(ctx, []store.Target{target})
	if s.active[target.ID].target.DueIn != 0 {
		t.Fatal("refresh restarted an unchanged monitor")
	}

	target.Interval = 20 * time.Millisecond
	target.DueIn = 0
	s.syncTargets(ctx, []store.Target{target})
	waitForCheck()
	waitForCheck()

	s.syncTargets(ctx, nil)
	s.workers.Wait()
	if len(s.active) != 0 {
		t.Fatal("removed monitor is still running")
	}
}
