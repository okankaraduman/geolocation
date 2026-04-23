package importer

import (
	"context"
	"strings"
	"testing"

	"example.com/geolocation-starter/pkg/geolocation/model"
)

type captureRepo struct{ inserted [][]model.Geolocation }

func (s *captureRepo) InsertBatch(_ context.Context, rows []model.Geolocation) error {
	cpy := make([]model.Geolocation, len(rows))
	copy(cpy, rows)
	s.inserted = append(s.inserted, cpy)
	return nil
}

func (s *captureRepo) FindByIP(context.Context, uint32) (*model.Geolocation, error) { return nil, nil }

func TestImport(t *testing.T) {
	csvData := `ip_address,country_code,country,city,latitude,longitude,mystery_value
200.106.141.15,si,Nepal,DuBuquemouth,-84.87503094689836,7.206435933364332,7823011346
200.106.141.15,si,Nepal,DuBuquemouth,-84.87503094689836,7.206435933364332,7823011346
bad-ip,gb,United Kingdom,London,51.5074,-0.1278,10
,gb,United Kingdom,London,51.5074,-0.1278,10
125.159.20.54,LI,Guyana,Port Karson,-78.2274228596799,-163.26218895343357,1337885276
`

	repo := &captureRepo{}
	stats, err := New(repo, 2, true).Import(context.Background(), strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stats.TotalRows != 5 || stats.AcceptedRows != 2 || stats.DiscardedRows != 3 ||
		stats.DuplicateRows != 1 || stats.InvalidRows != 1 || stats.MissingFieldRows != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	if len(repo.inserted) != 1 || len(repo.inserted[0]) != 2 {
		t.Fatalf("unexpected inserted rows: %+v", repo.inserted)
	}
}
