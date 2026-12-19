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

func uptime(ok, total int) *float64 {
	if total == 0 {
		return nil
	}
	pct := 100 * float64(ok) / float64(total)
	return &pct
}

func (s *Store) Status(ctx context.Context) ([]Status, error) {
	// Each monitor gets one summary row followed by its nonempty UTC days.
	rows, err := s.db.QueryContext(ctx, `
		SELECT m.id, m.name, m.url, m.interval_sec, m.expected_code, m.active, m.created_at,
		       last_check.ok, last_check.checked_at, now(), stats.*
		FROM monitors m
		LEFT JOIN LATERAL (
			SELECT ok, checked_at FROM checks WHERE monitor_id = m.id
			ORDER BY checked_at DESC, id DESC LIMIT 1
		) last_check ON true
		CROSS JOIN LATERAL (
			SELECT (now() AT TIME ZONE 'UTC')::date - (checked_at AT TIME ZONE 'UTC')::date AS age,
			       count(*), count(*) FILTER (WHERE ok),
			       100 * avg(ok::int) FILTER (WHERE checked_at >= now() - interval '24 hours'),
			       100 * avg(ok::int) FILTER (WHERE checked_at >= now() - interval '168 hours'),
			       avg(latency_ms) FILTER (WHERE checked_at >= now() - interval '24 hours')
			FROM checks
			WHERE monitor_id = m.id AND checked_at >= now() - interval '720 hours'
			GROUP BY GROUPING SETS ((), (age))
		) stats
		ORDER BY m.id, stats.age NULLS FIRST`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []Status{}
	for rows.Next() {
		var m Status
		var ok *bool
		var now time.Time
		var age *int
		var total, passed int
		if err := rows.Scan(&m.ID, &m.Name, &m.URL, &m.Interval, &m.Expected, &m.Active, &m.Created,
			&ok, &m.LastCheck, &now, &age, &total, &passed, &m.Uptime24h, &m.Uptime7d, &m.AvgLatency); err != nil {
			return nil, err
		}
		if age != nil {
			// The rolling 30-day window can include part of a 31st date.
			if *age >= 0 && *age < 30 {
				d := &result[len(result)-1].Days[29-*age]
				d.Checks = total
				d.Uptime = uptime(passed, total)
			}
			continue
		}
		switch {
		case !m.Active:
			m.State = "paused"
		case ok == nil:
			m.State = "pending"
		case *ok:
			m.State = "up"
		default:
			m.State = "down"
		}
		m.Uptime30d = uptime(passed, total)
		m.Days = make([]Day, 30)
		for i := range m.Days {
			m.Days[i].Date = now.UTC().AddDate(0, 0, i-29).Format(time.DateOnly)
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

type Point struct {
	Time    time.Time `json:"time"`
	Latency float64   `json:"latency_ms"`
}

func (s *Store) Latency(ctx context.Context, id int64, span string) ([]Point, error) {
	width, window := "5 minutes", "24 hours"
	if span == "7d" {
		width, window = "35 minutes", "168 hours"
	}
	rows, err := s.db.QueryContext(ctx, `
 SELECT date_bin($2::text::interval,c.checked_at,timestamptz 'epoch'),avg(c.latency_ms)
 FROM monitors m LEFT JOIN checks c ON c.monitor_id=m.id AND c.checked_at >= now()-$3::text::interval
 WHERE m.id=$1 GROUP BY 1 ORDER BY 1`, id, width, window)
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
