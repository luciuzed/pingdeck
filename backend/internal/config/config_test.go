package config

import "testing"

func TestCheckerSettings(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/pingdeck")
	t.Setenv("ADMIN_TOKEN", "test")
	t.Setenv("PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("SEED_DEMO", "")
	t.Setenv("RETENTION_DAYS", "")

	cfg, err := Load()
	if err != nil || cfg.SeedDemo || cfg.RetentionDays != 30 {
		t.Fatalf("unexpected defaults: seed=%v days=%d err=%v", cfg.SeedDemo, cfg.RetentionDays, err)
	}

	t.Setenv("SEED_DEMO", "true")
	t.Setenv("RETENTION_DAYS", "7")
	cfg, err = Load()
	if err != nil || !cfg.SeedDemo || cfg.RetentionDays != 7 {
		t.Fatal("could not enable demo monitors with seven-day retention", err)
	}

	for _, days := range []string{"0", "-1", "1.5", "garbage"} {
		t.Setenv("RETENTION_DAYS", days)
		if _, err := Load(); err == nil {
			t.Errorf("accepted retention %q", days)
		}
	}
	t.Setenv("RETENTION_DAYS", "30")
	t.Setenv("SEED_DEMO", "maybe")
	if _, err := Load(); err == nil {
		t.Error("invalid seed flag accepted")
	}
}
