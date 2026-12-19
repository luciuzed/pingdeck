package store

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) SeedDemo(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Remember the first run even if the owner deletes every demo later.
	var claimed bool
	err = tx.QueryRowContext(ctx, `
		INSERT INTO demo_seed DEFAULT VALUES
		ON CONFLICT DO NOTHING RETURNING id`).Scan(&claimed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, "LOCK TABLE monitors IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO monitors (name, url)
		SELECT * FROM (VALUES
			('Pingdeck', '/healthz'),
			('GitHub', 'https://github.com/'),
			('Cloudflare', 'https://www.cloudflare.com/'),
			('Example', 'https://example.com/')
		) AS demo(name, url)
		WHERE NOT EXISTS (SELECT 1 FROM monitors)`)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (l *Leader) Prune(ctx context.Context, days int) (int64, error) {
	result, err := l.conn.ExecContext(ctx, `
		DELETE FROM checks
		WHERE checked_at < now() - $1 * interval '24 hours'`, days)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
