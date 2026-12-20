package store

import "context"

func (l *Leader) Prune(ctx context.Context, days int) (int64, error) {
	result, err := l.conn.ExecContext(ctx, `
		DELETE FROM checks
		WHERE checked_at < now() - $1 * interval '24 hours'`, days)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
