package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"
)

func TestUptime(t *testing.T) {
	for _, tc := range []struct {
		ok, total int
		want      float64
	}{
		{0, 1, 0}, {1, 1, 100}, {3, 4, 75}, {1, 8, 12.5},
	} {
		got := uptime(tc.ok, tc.total)
		if got == nil || *got != tc.want {
			t.Errorf("%d/%d: want %v", tc.ok, tc.total, tc.want)
		}
	}
	if uptime(0, 0) != nil {
		t.Error("missing data should have no percentage")
	}
}

func TestDailyHistoryUsesUTC(t *testing.T) {
	// March 1 in UTC+7 is still February 29 in UTC.
	now := time.Date(2024, time.March, 1, 3, 0, 0, 0, time.FixedZone("UTC+7", 7*60*60))
	days := dailyHistory(now)
	if len(days) != 30 || days[0].Date != "2024-01-31" || days[29].Date != "2024-02-29" {
		t.Fatalf("expected January 31 through February 29, got %v", days)
	}
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to a dedicated empty database")
	}
	db, err := Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}

func addTestMonitor(t *testing.T, db *Store) Monitor {
	t.Helper()
	monitor, err := db.Create(t.Context(), Monitor{
		Name: "example", URL: "https://example.org", Expected: 200, Interval: 60,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t.Context is canceled before cleanup runs.
		err := db.Delete(context.Background(), monitor.ID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("delete monitor %d: %v", monitor.ID, err)
		}
	})
	return monitor
}

func onlyStatus(t *testing.T, db *Store) Status {
	t.Helper()
	monitors, err := db.Status(t.Context())
	if err != nil || len(monitors) != 1 {
		t.Fatalf("expected one monitor, got %v, error %v", monitors, err)
	}
	return monitors[0]
}

func acquireLeader(t *testing.T, db *Store) *Leader {
	t.Helper()
	leader, err := db.TryLeader(t.Context())
	if err != nil || leader == nil {
		t.Fatalf("acquire checker lock: %v", err)
	}
	return leader
}

func recordFirstCheck(t *testing.T, db *Store, monitor Monitor) {
	t.Helper()
	ctx := t.Context()
	leader := acquireLeader(t, db)
	defer leader.Close()
	other, err := db.TryLeader(ctx)
	if other != nil {
		other.Close()
		t.Fatal("second session acquired the same lock")
	}
	if err != nil {
		t.Fatal(err)
	}
	targets, err := leader.Targets(ctx)
	if err != nil || len(targets) != 1 || targets[0].DueIn != 0 {
		t.Fatalf("new monitor should be due immediately: %v, %v", targets, err)
	}
	saved, err := leader.Record(ctx, Check{MonitorID: monitor.ID, OK: true, LatencyMS: 10})
	if err != nil || !saved {
		t.Fatalf("record first check: saved=%t, error %v", saved, err)
	}
}

func TestCheckerTakeoverRespectsLastCheck(t *testing.T) {
	ctx := t.Context()
	db := openTestStore(t)
	monitor := addTestMonitor(t, db)
	recordFirstCheck(t, db, monitor)

	successor := acquireLeader(t, db)
	defer successor.Close()
	targets, err := successor.Targets(ctx)
	if err != nil || len(targets) != 1 || targets[0].DueIn <= 0 {
		t.Fatalf("successor should wait for next interval: %v, %v", targets, err)
	}
}

func TestMonitorHistoryAndRetention(t *testing.T) {
	ctx := t.Context()
	db := openTestStore(t)
	before, err := db.Status(ctx)
	if err != nil || len(before) != 0 {
		t.Fatalf("expected empty test database: %v", err)
	}
	monitor := addTestMonitor(t, db)
	if got := onlyStatus(t, db); got.State != "pending" || got.Uptime30d != nil || len(got.Days) != 30 {
		t.Fatal(got)
	}
	if points, err := db.Latency(ctx, monitor.ID, "24h"); err != nil || len(points) != 0 {
		t.Fatal(points, err)
	}

	_, err = db.db.ExecContext(ctx, `
		INSERT INTO checks (monitor_id, checked_at, ok, latency_ms) VALUES
			($1, now(), true, 10),
			($1, now() - interval '2 days', false, 50),
			($1, now() - interval '10 days', false, 20),
			($1, now() - interval '11 days', true, 20),
			($1, now() - interval '31 days', false, 100)`, monitor.ID)
	if err != nil {
		t.Fatal(err)
	}

	got := onlyStatus(t, db)
	if got.State != "up" {
		t.Fatalf("latest check should be up, got %s", got.State)
	}
	assertValue(t, "day uptime", got.Uptime24h, 100)
	assertValue(t, "week uptime", got.Uptime7d, 50)
	assertValue(t, "month uptime", got.Uptime30d, 50)
	assertValue(t, "average latency", got.AvgLatency, 10)
	if got.Days[27].Checks != 1 || got.Days[28].Uptime != nil {
		t.Fatal("unexpected daily checks")
	}

	for span, want := range map[string]int{"24h": 1, "7d": 2} {
		points, err := db.Latency(ctx, monitor.ID, span)
		if err != nil || len(points) != want || points[want-1].Latency != 10 {
			t.Fatal(span, points, err)
		}
	}

	leader := acquireLeader(t, db)
	defer leader.Close()
	count, err := leader.Prune(ctx, 30)
	if err != nil || count != 1 {
		t.Fatalf("expected one expired check, removed %d: %v", count, err)
	}
	assertValue(t, "uptime after pruning", onlyStatus(t, db).Uptime30d, 50)
}

func TestPauseRejectsInFlightResults(t *testing.T) {
	ctx := t.Context()
	db := openTestStore(t)
	monitor := addTestMonitor(t, db)
	leader := acquireLeader(t, db)
	defer leader.Close()
	if saved, err := leader.Record(ctx, Check{MonitorID: monitor.ID, OK: true}); err != nil || !saved {
		t.Fatalf("record initial check: saved=%t, error %v", saved, err)
	}

	active := false
	if _, err := db.Update(ctx, monitor.ID, nil, nil, &active); err != nil {
		t.Fatal(err)
	}
	if onlyStatus(t, db).State != "paused" {
		t.Fatal("pause failed")
	}
	targets, err := leader.Targets(ctx)
	if err != nil || len(targets) != 0 {
		t.Fatalf("paused monitor still scheduled: %v, %v", targets, err)
	}
	if saved, err := leader.Record(ctx, Check{MonitorID: monitor.ID, OK: false}); err != nil || saved {
		t.Fatalf("late check: saved=%t, error %v", saved, err)
	}
	assertValue(t, "uptime after pause", onlyStatus(t, db).Uptime24h, 100)
}

func TestDeleteMonitorRemovesChecks(t *testing.T) {
	ctx := t.Context()
	db := openTestStore(t)
	monitor := addTestMonitor(t, db)
	leader := acquireLeader(t, db)
	defer leader.Close()
	if saved, err := leader.Record(ctx, Check{MonitorID: monitor.ID}); err != nil || !saved {
		t.Fatalf("record check: saved=%t, error %v", saved, err)
	}

	if err := db.Delete(ctx, monitor.ID); err != nil {
		t.Fatal(err)
	}
	var remaining int
	row := db.db.QueryRowContext(ctx, "SELECT count(*) FROM checks WHERE monitor_id=$1", monitor.ID)
	if err := row.Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("expected no checks after delete, found %d, error %v", remaining, err)
	}
}

func TestMonitorLimit(t *testing.T) {
	db := openTestStore(t)
	var monitor Monitor
	for range 25 {
		monitor = addTestMonitor(t, db)
	}
	if _, err := db.Create(t.Context(), monitor); !errors.Is(err, ErrLimit) {
		t.Fatalf("expected monitor limit on the 26th monitor, got %v", err)
	}
}

func assertValue(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s missing", name)
	}
	if *got != want {
		t.Errorf("%s = %v, want %v", name, *got, want)
	}
}
