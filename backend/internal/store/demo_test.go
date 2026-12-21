package store

import "testing"

func TestDeletingSamplesKeepsThePageEmpty(t *testing.T) {
	ctx := t.Context()
	db := openTestStore(t)

	// Keep the fixture in its own schema, even on a repeated test run.
	db.db.SetMaxOpenConns(1)
	if _, err := db.db.ExecContext(ctx, "CREATE TEMP TABLE monitors (LIKE public.monitors INCLUDING ALL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, "CREATE TEMP TABLE demo_seed (LIKE public.demo_seed INCLUDING ALL)"); err != nil {
		t.Fatal(err)
	}

	for _, want := range []int{4, 0} {
		if err := db.SeedDemo(ctx); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := db.db.QueryRowContext(ctx, "SELECT count(*) FROM pg_temp.monitors").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != want {
			t.Fatalf("got %d samples, want %d", count, want)
		}
		if _, err := db.db.ExecContext(ctx, "DELETE FROM pg_temp.monitors"); err != nil {
			t.Fatal(err)
		}
	}
}
