package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"example.com/geolocation-starter/pkg/geolocation/model"
)

type Repository interface {
	InsertBatch(ctx context.Context, rows []model.Geolocation) error
	FindByIP(ctx context.Context, ip uint32) (*model.Geolocation, error)
}

var ErrNotFound = errors.New("geolocation not found")

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) InsertBatch(ctx context.Context, rows []model.Geolocation) error {
	if len(rows) == 0 {
		return nil
	}
	parts := make([]string, 0, len(rows))
	args := make([]any, 0, len(rows)*7)
	for i, row := range rows {
		base := i*7 + 1
		parts = append(parts, fmt.Sprintf("($%d,$%d,$%d,$%d,$%d,$%d,$%d)", base, base+1, base+2, base+3, base+4, base+5, base+6))
		args = append(args, row.IPAddress, row.CountryCode, row.CountryName, row.CityName, row.Latitude, row.Longitude, row.MysteryValue)
	}
	q := `INSERT INTO geolocations (ip_address, country_code, country_name, city_name, latitude, longitude, mystery_value)
		VALUES ` + strings.Join(parts, ",") + `
		ON CONFLICT (ip_address) DO UPDATE SET
			country_code = EXCLUDED.country_code,
			country_name = EXCLUDED.country_name,
			city_name = EXCLUDED.city_name,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			mystery_value = EXCLUDED.mystery_value,
			updated_at = NOW()`
	_, err := r.db.ExecContext(ctx, q, args...)
	return err
}

func (r *PostgresRepository) FindByIP(ctx context.Context, ip uint32) (*model.Geolocation, error) {
	const q = `SELECT id, ip_address, country_code, country_name, city_name, latitude, longitude, mystery_value, created_at, updated_at
		FROM geolocations
		WHERE ip_address = $1
		LIMIT 1`
	var row model.Geolocation
	err := r.db.QueryRowContext(ctx, q, ip).Scan(
		&row.ID, &row.IPAddress, &row.CountryCode, &row.CountryName,
		&row.CityName, &row.Latitude, &row.Longitude, &row.MysteryValue, &row.CreatedAt, &row.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}
