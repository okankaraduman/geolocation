package geolocation

import (
	"context"
	"database/sql"
	"io"

	"example.com/geolocation-starter/pkg/geolocation/importer"
	"example.com/geolocation-starter/pkg/geolocation/model"
	"example.com/geolocation-starter/pkg/geolocation/repository"
	"example.com/geolocation-starter/pkg/geolocation/service"
)

var (
	ErrInvalidIP = service.ErrInvalidIP
	ErrNotFound  = repository.ErrNotFound
)

type Geolocation = model.Geolocation
type Location = model.Location
type ImportStats = model.ImportStats

type ImportService interface {
	Import(ctx context.Context, r io.Reader) (ImportStats, error)
}

type LookupService interface {
	LookupByIP(ctx context.Context, ip string) (*Location, error)
}

func NewImportService(db *sql.DB, batchSize int, hasHeader bool) ImportService {
	repo := repository.NewPostgresRepository(db)
	return importer.New(repo, batchSize, hasHeader)
}

func NewLookupService(db *sql.DB) LookupService {
	repo := repository.NewPostgresRepository(db)
	return service.New(repo)
}
