package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_PORT", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_SSLMODE", "")
	t.Setenv("IMPORT_BATCH_SIZE", "")
	t.Setenv("IMPORT_HAS_HEADER", "")

	cfg := Load()

	if cfg.Port != 8080 {
		t.Fatalf("expected default port 8080, got %d", cfg.Port)
	}
	if cfg.DB.Host != "localhost" || cfg.DB.Port != 5432 || cfg.DB.User != "postgres" ||
		cfg.DB.Password != "postgres" || cfg.DB.Name != "geolocation" || cfg.DB.SSLMode != "disable" {
		t.Fatalf("unexpected default db config: %+v", cfg.DB)
	}
	if cfg.Import.BatchSize != 1000 || !cfg.Import.HasHeader {
		t.Fatalf("unexpected default import config: %+v", cfg.Import)
	}
}

func TestLoadUsesEnvOverrides(t *testing.T) {
	t.Setenv("APP_PORT", "9090")
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "15432")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "geo")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("IMPORT_BATCH_SIZE", "250")
	t.Setenv("IMPORT_HAS_HEADER", "false")

	cfg := Load()

	if cfg.Port != 9090 {
		t.Fatalf("expected port 9090, got %d", cfg.Port)
	}
	if cfg.DB.Host != "db" || cfg.DB.Port != 15432 || cfg.DB.User != "app" ||
		cfg.DB.Password != "secret" || cfg.DB.Name != "geo" || cfg.DB.SSLMode != "require" {
		t.Fatalf("unexpected db config: %+v", cfg.DB)
	}
	if cfg.Import.BatchSize != 250 || cfg.Import.HasHeader {
		t.Fatalf("unexpected import config: %+v", cfg.Import)
	}
}

func TestLoadFallsBackForInvalidNumbersAndBools(t *testing.T) {
	t.Setenv("APP_PORT", "bad")
	t.Setenv("DB_PORT", "bad")
	t.Setenv("IMPORT_BATCH_SIZE", "bad")
	t.Setenv("IMPORT_HAS_HEADER", "bad")

	cfg := Load()

	if cfg.Port != 8080 {
		t.Fatalf("expected default port for invalid input, got %d", cfg.Port)
	}
	if cfg.DB.Port != 5432 {
		t.Fatalf("expected default db port for invalid input, got %d", cfg.DB.Port)
	}
	if cfg.Import.BatchSize != 1000 {
		t.Fatalf("expected default batch size for invalid input, got %d", cfg.Import.BatchSize)
	}
	if !cfg.Import.HasHeader {
		t.Fatalf("expected default hasHeader for invalid input, got %v", cfg.Import.HasHeader)
	}
}

func TestDSN(t *testing.T) {
	dsn := DBConfig{
		Host:     "db",
		Port:     5432,
		User:     "postgres",
		Password: "postgres",
		Name:     "geolocation",
		SSLMode:  "disable",
	}.DSN()

	want := "host=db port=5432 user=postgres password=postgres dbname=geolocation sslmode=disable"
	if dsn != want {
		t.Fatalf("unexpected dsn: %q", dsn)
	}
}
