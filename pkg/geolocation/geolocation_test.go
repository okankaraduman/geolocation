package geolocation

import (
	"database/sql"
	"testing"
)

func TestNewImportService(t *testing.T) {
	db := &sql.DB{}
	svc := NewImportService(db, 100, true)
	if svc == nil {
		t.Fatal("expected import service")
	}
}

func TestNewLookupService(t *testing.T) {
	db := &sql.DB{}
	svc := NewLookupService(db)
	if svc == nil {
		t.Fatal("expected lookup service")
	}
}
