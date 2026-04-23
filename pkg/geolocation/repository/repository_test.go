package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"example.com/geolocation-starter/internal/config"
	"example.com/geolocation-starter/pkg/geolocation/model"
	_ "github.com/lib/pq"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	cfg := config.Load()
	db, err := sql.Open("postgres", cfg.DB.DSN())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		t.Skipf("postgres not available for repository integration tests: %v", err)
	}

	return db
}

func deleteTestRows(t *testing.T, db *sql.DB, ips ...uint32) {
	t.Helper()

	if len(ips) == 0 {
		return
	}

	args := make([]any, len(ips))
	placeholders := make([]string, len(ips))
	for i, ip := range ips {
		args[i] = ip
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}

	query := "DELETE FROM geolocations WHERE ip_address IN (" + placeholders[0]
	for i := 1; i < len(placeholders); i++ {
		query += "," + placeholders[i]
	}
	query += ")"

	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("cleanup test rows: %v", err)
	}
}

func TestNewPostgresRepository(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { db.Close() })

	repo := NewPostgresRepository(db)
	if repo == nil {
		t.Fatal("expected repository instance")
	}
}

func TestInsertBatchAndFindByIP(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { db.Close() })

	repo := NewPostgresRepository(db)
	ctx := context.Background()
	ip := uint32(3362428175)

	deleteTestRows(t, db, ip)
	t.Cleanup(func() { deleteTestRows(t, db, ip) })

	rows := []model.Geolocation{
		{
			IPAddress:    ip,
			CountryCode:  "SI",
			CountryName:  "Nepal",
			CityName:     "DuBuquemouth",
			Latitude:     -84.87503094689836,
			Longitude:    7.206435933364332,
			MysteryValue: "7823011346",
		},
	}

	if err := repo.InsertBatch(ctx, rows); err != nil {
		t.Fatalf("insert batch: %v", err)
	}

	got, err := repo.FindByIP(ctx, ip)
	if err != nil {
		t.Fatalf("find by ip: %v", err)
	}

	if got.IPAddress != ip || got.CountryCode != "SI" || got.CityName != "DuBuquemouth" {
		t.Fatalf("unexpected row: %+v", got)
	}
}

func TestInsertBatchUpsertsExistingIP(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { db.Close() })

	repo := NewPostgresRepository(db)
	ctx := context.Background()
	ip := uint32(2107832398)

	deleteTestRows(t, db, ip)
	t.Cleanup(func() { deleteTestRows(t, db, ip) })

	initial := []model.Geolocation{
		{
			IPAddress:    ip,
			CountryCode:  "CZ",
			CountryName:  "Nicaragua",
			CityName:     "New Neva",
			Latitude:     -68.31023296602508,
			Longitude:    -37.62435199624531,
			MysteryValue: "7301823115",
		},
	}
	updated := []model.Geolocation{
		{
			IPAddress:    ip,
			CountryCode:  "LI",
			CountryName:  "Guyana",
			CityName:     "Port Karson",
			Latitude:     -78.2274228596799,
			Longitude:    -163.26218895343357,
			MysteryValue: "1337885276",
		},
	}

	if err := repo.InsertBatch(ctx, initial); err != nil {
		t.Fatalf("insert initial row: %v", err)
	}
	if err := repo.InsertBatch(ctx, updated); err != nil {
		t.Fatalf("upsert updated row: %v", err)
	}

	got, err := repo.FindByIP(ctx, ip)
	if err != nil {
		t.Fatalf("find updated row: %v", err)
	}

	if got.CountryCode != "LI" || got.CountryName != "Guyana" || got.CityName != "Port Karson" {
		t.Fatalf("expected updated row, got %+v", got)
	}
}

func TestInsertBatchEmptyRows(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { db.Close() })

	repo := NewPostgresRepository(db)
	if err := repo.InsertBatch(context.Background(), nil); err != nil {
		t.Fatalf("expected nil error for empty batch, got %v", err)
	}
}

func TestFindByIPNotFound(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { db.Close() })

	repo := NewPostgresRepository(db)
	ctx := context.Background()
	ip := uint32(4294967294)

	deleteTestRows(t, db, ip)

	_, err := repo.FindByIP(ctx, ip)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
