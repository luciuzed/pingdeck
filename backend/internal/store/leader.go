package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"time"
)

// The lock and all check writes use the same session. A disconnected
// replica can't keep writing after another replica takes over.
type Leader struct {
	conn *sql.Conn
}

func (s *Store) TryLeader(ctx context.Context) (*Leader, error) {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return nil, err
	}

	const lockID = 73192541
	var acquired bool
	err = conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", lockID).Scan(&acquired)
	if err != nil {
		discard(conn)
		return nil, err
	}
	if !acquired {
		return nil, conn.Close()
	}

	return &Leader{conn: conn}, nil
}

func (l *Leader) Close() {
	discard(l.conn)
}

// Conn.Close alone would return the locked session to the pool.
func discard(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}

type Target struct {
	ID       int64
	URL      string
	Expected int
	Interval time.Duration
	DueIn    time.Duration
	LastOK   *bool
}

func (l *Leader) Targets(ctx context.Context) ([]Target, error) {
	const query = `
		SELECT m.id, m.url, m.expected_code, m.interval_sec, last_check.ok,
		       extract(epoch FROM now() - last_check.checked_at)::float8
		FROM monitors m
		LEFT JOIN LATERAL (
			SELECT checked_at, ok FROM checks
			WHERE monitor_id = m.id
			ORDER BY checked_at DESC, id DESC LIMIT 1
		) last_check ON true
		WHERE m.active`

	rows, err := l.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var targets []Target
	for rows.Next() {
		var target Target
		var seconds int
		var secondsSinceCheck *float64
		err := rows.Scan(&target.ID, &target.URL, &target.Expected, &seconds, &target.LastOK, &secondsSinceCheck)
		if err != nil {
			return nil, err
		}

		target.Interval = time.Duration(seconds) * time.Second
		if secondsSinceCheck != nil {
			elapsed := time.Duration(*secondsSinceCheck * float64(time.Second))
			target.DueIn = max(0, target.Interval-elapsed)
		}
		targets = append(targets, target)
	}
	return targets, rows.Err()
}
