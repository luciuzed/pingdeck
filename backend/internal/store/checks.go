package store

import (
	"context"
	"database/sql"
	"time"
)

type Check struct {
	MonitorID  int64
	OK         bool
	StatusCode *int
	LatencyMS  int
	Error      string
}

func (l *Leader) Record(ctx context.Context, c Check) (bool, error) {
	// A monitor may have been paused or deleted while the request was in flight.
	const query = `
		INSERT INTO checks (monitor_id, ok, status_code, latency_ms, error)
		SELECT id, $2, $3, $4, nullif($5, '')
		FROM monitors
		WHERE id = $1 AND active`

	result, err := l.conn.ExecContext(ctx, query, c.MonitorID, c.OK, c.StatusCode, c.LatencyMS, c.Error)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

const historyDays = 30

type Day struct {
	Date   string   `json:"date"`
	Checks int      `json:"checks"`
	Uptime *float64 `json:"uptime"`
}

type Status struct {
	Monitor
	State      string     `json:"state"`
	LastCheck  *time.Time `json:"last_check"`
	Uptime24h  *float64   `json:"uptime_24h"`
	Uptime7d   *float64   `json:"uptime_7d"`
	Uptime30d  *float64   `json:"uptime_30d"`
	AvgLatency *float64   `json:"avg_latency_ms_24h"`
	Days       []Day      `json:"days"`
}

func uptime(passed, total int) *float64 {
	if total == 0 {
		return nil
	}
	percent := 100 * float64(passed) / float64(total)
	return &percent
}

func monitorState(active bool, lastOK *bool) string {
	switch {
	case !active:
		return "paused"
	case lastOK == nil:
		return "pending"
	case *lastOK:
		return "up"
	default:
		return "down"
	}
}

func dailyHistory(now time.Time) []Day {
	days := make([]Day, historyDays)
	firstDay := now.UTC().AddDate(0, 0, 1-historyDays)
	for i := range days {
		days[i].Date = firstDay.AddDate(0, 0, i).Format(time.DateOnly)
	}
	return days
}

// GROUPING SETS returns one summary (NULL days_ago) and one row per UTC
// date with checks. Sorting the summary first lets us fill in the days in order.
const statusQuery = `
		SELECT m.id, m.name, m.url, m.interval_sec, m.expected_code, m.active, m.created_at,
		       last_check.ok, last_check.checked_at, now(),
		       stats.days_ago, stats.total, stats.passed,
		       stats.uptime_24h, stats.uptime_7d, stats.latency_24h
		FROM monitors m
		LEFT JOIN LATERAL (
			SELECT ok, checked_at FROM checks WHERE monitor_id = m.id
			ORDER BY checked_at DESC, id DESC LIMIT 1
		) last_check ON true
		CROSS JOIN LATERAL (
			SELECT (now() AT TIME ZONE 'UTC')::date - (checked_at AT TIME ZONE 'UTC')::date AS days_ago,
			       count(*) AS total,
			       count(*) FILTER (WHERE ok) AS passed,
			       100 * avg(ok::int) FILTER (WHERE checked_at >= now() - interval '24 hours') AS uptime_24h,
			       100 * avg(ok::int) FILTER (WHERE checked_at >= now() - interval '168 hours') AS uptime_7d,
			       avg(latency_ms) FILTER (WHERE checked_at >= now() - interval '24 hours') AS latency_24h
			FROM checks
			WHERE monitor_id = m.id AND checked_at >= now() - interval '720 hours'
			GROUP BY GROUPING SETS ((), (days_ago))
		) stats
		ORDER BY m.id, stats.days_ago NULLS FIRST`

func (s *Store) Status(ctx context.Context) ([]Status, error) {
	rows, err := s.db.QueryContext(ctx, statusQuery)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	monitors := []Status{}
	for rows.Next() {
		var monitor Status
		var lastOK *bool
		var now time.Time
		var daysAgo *int
		var total, passed int
		err := rows.Scan(
			&monitor.ID, &monitor.Name, &monitor.URL, &monitor.Interval,
			&monitor.Expected, &monitor.Active, &monitor.Created,
			&lastOK, &monitor.LastCheck, &now, &daysAgo, &total, &passed,
			&monitor.Uptime24h, &monitor.Uptime7d, &monitor.AvgLatency,
		)
		if err != nil {
			return nil, err
		}

		if daysAgo == nil {
			monitor.State = monitorState(monitor.Active, lastOK)
			monitor.Uptime30d = uptime(passed, total)
			monitor.Days = dailyHistory(now)
			monitors = append(monitors, monitor)
			continue
		}

		// The rolling 720-hour total may include part of a 31st calendar day.
		if *daysAgo < 0 || *daysAgo >= historyDays {
			continue
		}
		days := monitors[len(monitors)-1].Days
		day := &days[historyDays-1-*daysAgo]
		day.Checks = total
		day.Uptime = uptime(passed, total)
	}
	return monitors, rows.Err()
}

type Point struct {
	Time    time.Time `json:"time"`
	Latency float64   `json:"latency_ms"`
}

func (s *Store) Latency(ctx context.Context, id int64, span string) ([]Point, error) {
	bucket, window := "5 minutes", "24 hours"
	if span == "7d" {
		bucket, window = "35 minutes", "168 hours"
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT date_bin($2::text::interval, c.checked_at, timestamptz 'epoch'),
		       avg(c.latency_ms)
		FROM monitors m
		LEFT JOIN checks c ON c.monitor_id = m.id AND c.checked_at >= now() - $3::text::interval
		WHERE m.id = $1
		GROUP BY 1
		ORDER BY 1`, id, bucket, window)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var points []Point
	for rows.Next() {
		var at *time.Time
		var ms *float64
		if err := rows.Scan(&at, &ms); err != nil {
			return nil, err
		}
		// The left join returns one empty row for a monitor without checks.
		if at == nil {
			return []Point{}, nil
		}
		points = append(points, Point{*at, *ms})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if points == nil {
		return nil, sql.ErrNoRows
	}
	return points, nil
}
