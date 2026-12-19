package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrLimit = errors.New("monitor limit reached (25)")

type Monitor struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	URL      string    `json:"url"`
	Interval int       `json:"interval_sec"`
	Expected int       `json:"expected_code"`
	Active   bool      `json:"active"`
	Created  time.Time `json:"created_at"`
}

const columns = "id, name, url, interval_sec, expected_code, active, created_at"

func scanMonitor(row *sql.Row) (Monitor, error) {
	var m Monitor
	err := row.Scan(&m.ID, &m.Name, &m.URL, &m.Interval, &m.Expected, &m.Active, &m.Created)
	return m, err
}

func (s *Store) Create(ctx context.Context, m Monitor) (Monitor, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Monitor{}, err
	}
	defer func() { _ = tx.Rollback() }()
	// Serialize inserts across replicas so two requests can't take the last slot.
	if _, err = tx.ExecContext(ctx, "LOCK TABLE monitors IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return Monitor{}, err
	}
	saved, err := scanMonitor(tx.QueryRowContext(ctx, `
 INSERT INTO monitors (name,url,interval_sec,expected_code)
 SELECT $1,$2,$3,$4 WHERE (SELECT count(*) FROM monitors)<25
 RETURNING `+columns, m.Name, m.URL, m.Interval, m.Expected))
	if errors.Is(err, sql.ErrNoRows) {
		return Monitor{}, ErrLimit
	}
	if err != nil {
		return Monitor{}, err
	}
	return saved, tx.Commit()
}

func (s *Store) Update(ctx context.Context, id int64, name *string, interval *int, active *bool) (Monitor, error) {
	return scanMonitor(s.db.QueryRowContext(ctx, `
 UPDATE monitors SET name=coalesce($2,name), interval_sec=coalesce($3,interval_sec),
 active=coalesce($4,active) WHERE id=$1 RETURNING `+columns, id, name, interval, active))
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	var deleted int64
	return s.db.QueryRowContext(ctx, "DELETE FROM monitors WHERE id=$1 RETURNING id", id).Scan(&deleted)
}
