package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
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

func TestPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to a dedicated empty database")
	}
	ctx := context.Background()
	db, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	before, err := db.Status(ctx)
	if err != nil || len(before) != 0 {
		t.Fatalf("expected empty test database: %v", err)
	}
	input := Monitor{Name: "example", URL: "https://example.org", Expected: 200, Interval: 60}
	var ids []int64
	defer func() {
		for _, id := range ids {
			if err := db.Delete(ctx, id); err != nil && !errors.Is(err, sql.ErrNoRows) {
				t.Errorf("delete test monitor %d: %v", id, err)
			}
		}
	}()
	add := func() Monitor {
		m, err := db.Create(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, m.ID)
		return m
	}
	m := add()
	status := func() Status {
		list, err := db.Status(ctx)
		if err != nil || len(list) != 1 {
			t.Fatalf("status: %v, %v", list, err)
		}
		return list[0]
	}
	if got := status(); got.State != "pending" || got.Uptime30d != nil || len(got.Days) != 30 {
		t.Fatal(got)
	}
	if points, err := db.Latency(ctx, m.ID, "24h"); err != nil || len(points) != 0 {
		t.Fatal(points, err)
	}
	leader, err := db.TryLeader(ctx)
	if err != nil || leader == nil {
		t.Fatalf("acquire checker lock: %v", err)
	}
	other, err := db.TryLeader(ctx)
	if err != nil || other != nil {
		t.Fatalf("second session should wait: %v", err)
	}
	targets, err := leader.Targets(ctx)
	if err != nil || len(targets) != 1 || targets[0].DueIn != 0 {
		t.Fatalf("new monitor should be due immediately: %v, %v", targets, err)
	}
	if saved, err := leader.Record(ctx, Check{MonitorID: m.ID, OK: true, LatencyMS: 10}); err != nil || !saved {
		t.Fatal(err)
	}
	leader.Close()
	successor, err := db.TryLeader(ctx)
	if err != nil || successor == nil {
		t.Fatalf("take over checker lock: %v", err)
	}
	defer successor.Close()
	targets, err = successor.Targets(ctx)
	if err != nil || len(targets) != 1 || targets[0].DueIn <= 0 {
		t.Fatalf("successor should wait for next interval: %v, %v", targets, err)
	}
	_, err = db.db.ExecContext(ctx, `INSERT INTO checks(monitor_id,checked_at,ok,latency_ms)
 VALUES ($1,now()-interval '2 days',false,50),($1,now()-interval '10 days',false,20),
 ($1,now()-interval '11 days',true,20),($1,now()-interval '31 days',false,100)`, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	got := status()
	if got.State != "up" || *got.Uptime24h != 100 || *got.Uptime7d != 50 || *got.Uptime30d != 50 || *got.AvgLatency != 10 || got.Days[27].Checks != 1 || got.Days[28].Uptime != nil {
		t.Fatal(got)
	}
	for span, want := range map[string]int{"24h": 1, "7d": 2} {
		points, err := db.Latency(ctx, m.ID, span)
		if err != nil || len(points) != want || points[want-1].Latency != 10 {
			t.Fatal(span, points, err)
		}
	}
	count, err := successor.Prune(ctx, 30)
	if err != nil || count != 1 {
		t.Fatalf("expected one expired check, removed %d: %v", count, err)
	}
	if *status().Uptime30d != 50 {
		t.Fatal("cleanup changed recent uptime")
	}
	active := false
	if _, err := db.Update(ctx, m.ID, nil, nil, &active); err != nil {
		t.Fatal(err)
	}
	if status().State != "paused" {
		t.Fatal("pause failed")
	}
	targets, err = successor.Targets(ctx)
	if err != nil || len(targets) != 0 {
		t.Fatalf("paused monitor still scheduled: %v, %v", targets, err)
	}
	if saved, err := successor.Record(ctx, Check{MonitorID: m.ID, OK: false}); err != nil || saved {
		t.Fatal(err)
	}
	if *status().Uptime24h != 100 {
		t.Fatal("saved a result after pause")
	}
	for range 24 {
		add()
	}
	if _, err := db.Create(ctx, input); !errors.Is(err, ErrLimit) {
		t.Fatal("expected monitor limit", err)
	}
	if err := db.Delete(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.db.QueryRowContext(ctx, "SELECT count(*) FROM checks WHERE monitor_id=$1", m.ID).Scan(&n); err != nil || n != 0 {
		t.Fatal("cascade failed", err)
	}
}
