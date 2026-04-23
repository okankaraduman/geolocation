package importer

import (
	"context"
	"encoding/csv"
	"io"
	"time"

	"example.com/geolocation-starter/pkg/geolocation/model"
	"example.com/geolocation-starter/pkg/geolocation/repository"
	"example.com/geolocation-starter/pkg/geolocation/validator"
)

type Service struct {
	repo      repository.Repository
	batchSize int
	hasHeader bool
}

func New(repo repository.Repository, batchSize int, hasHeader bool) *Service {
	if batchSize <= 0 {
		batchSize = 1000
	}
	return &Service{repo: repo, batchSize: batchSize, hasHeader: hasHeader}
}

func (s *Service) Import(ctx context.Context, r io.Reader) (model.ImportStats, error) {
	stats := model.ImportStats{StartedAt: time.Now().UTC()}
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	if s.hasHeader {
		if _, err := reader.Read(); err != nil {
			return finish(stats), err
		}
	}

	seen := map[string]struct{}{}
	batch := make([]model.Geolocation, 0, s.batchSize)

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := s.repo.InsertBatch(ctx, batch); err != nil {
			return err
		}
		batch = batch[:0]
		return nil
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		stats.TotalRows++
		if err != nil {
			stats.DiscardedRows++
			stats.InvalidRows++
			continue
		}

		res, _ := validator.ValidateRecord(record)
		if res.MissingField {
			stats.DiscardedRows++
			stats.MissingFieldRows++
			continue
		}
		if res.Invalid {
			stats.DiscardedRows++
			stats.InvalidRows++
			continue
		}
		if _, ok := seen[res.DeduplicationKey]; ok {
			stats.DiscardedRows++
			stats.DuplicateRows++
			continue
		}

		seen[res.DeduplicationKey] = struct{}{}
		batch = append(batch, res.Geolocation)
		stats.AcceptedRows++

		if len(batch) >= s.batchSize {
			if err := flush(); err != nil {
				return finish(stats), err
			}
		}
	}

	if err := flush(); err != nil {
		return finish(stats), err
	}
	return finish(stats), nil
}

func finish(stats model.ImportStats) model.ImportStats {
	stats.FinishedAt = time.Now().UTC()
	stats.Elapsed = stats.FinishedAt.Sub(stats.StartedAt)
	return stats
}
