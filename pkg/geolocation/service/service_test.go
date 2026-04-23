package service

import (
	"context"
	"errors"
	"testing"

	"example.com/geolocation-starter/pkg/geolocation/model"
	"example.com/geolocation-starter/pkg/geolocation/repository"
)

type stubRepo struct{ find func(context.Context, uint32) (*model.Geolocation, error) }

func (s stubRepo) InsertBatch(context.Context, []model.Geolocation) error { return nil }
func (s stubRepo) FindByIP(ctx context.Context, ip uint32) (*model.Geolocation, error) {
	return s.find(ctx, ip)
}

func TestIPv4ToUint32(t *testing.T) {
	got, err := IPv4ToUint32("8.8.8.8")
	if err != nil || got != 134744072 {
		t.Fatalf("got (%d, %v)", got, err)
	}
}

func TestIPv4ToUint32Invalid(t *testing.T) {
	_, err := IPv4ToUint32("bad-ip")
	if !errors.Is(err, ErrInvalidIP) {
		t.Fatalf("got %v", err)
	}
}

func TestLookupByIP(t *testing.T) {
	svc := New(stubRepo{
		find: func(context.Context, uint32) (*model.Geolocation, error) {
			return &model.Geolocation{
				CountryCode:  "US",
				CountryName:  "United States",
				CityName:     "Mountain View",
				Latitude:     37.3861,
				Longitude:    -122.0839,
				MysteryValue: "42",
			}, nil
		},
	})

	loc, err := svc.LookupByIP(context.Background(), "8.8.8.8")
	if err != nil || loc.City != "Mountain View" {
		t.Fatalf("got (%+v, %v)", loc, err)
	}
}

func TestLookupByIPNotFound(t *testing.T) {
	svc := New(stubRepo{
		find: func(context.Context, uint32) (*model.Geolocation, error) {
			return nil, repository.ErrNotFound
		},
	})

	_, err := svc.LookupByIP(context.Background(), "8.8.8.8")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}
