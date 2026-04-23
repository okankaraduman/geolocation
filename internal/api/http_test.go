package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/geolocation-starter/pkg/geolocation"
)

type stubLookupService struct {
	lookup func(context.Context, string) (*geolocation.Location, error)
}

func (s stubLookupService) LookupByIP(ctx context.Context, ip string) (*geolocation.Location, error) {
	return s.lookup(ctx, ip)
}

func TestGeolocationHandlerSuccess(t *testing.T) {
	mux := NewMux(stubLookupService{
		lookup: func(context.Context, string) (*geolocation.Location, error) {
			return &geolocation.Location{
				IP:           "200.106.141.15",
				CountryCode:  "SI",
				Country:      "Nepal",
				City:         "DuBuquemouth",
				Latitude:     -84.87503094689836,
				Longitude:    7.206435933364332,
				MysteryValue: "7823011346",
			}, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/geolocations/200.106.141.15", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp dataResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	data, ok := resp.Data.(map[string]any)
	if !ok {
		t.Fatalf("unexpected data payload: %#v", resp.Data)
	}
	if data["ip"] != "200.106.141.15" {
		t.Fatalf("unexpected ip: %#v", data["ip"])
	}
	if data["country_code"] != "SI" {
		t.Fatalf("unexpected country_code: %#v", data["country_code"])
	}
}

func TestGeolocationHandlerInvalidIP(t *testing.T) {
	mux := NewMux(stubLookupService{
		lookup: func(context.Context, string) (*geolocation.Location, error) {
			return nil, geolocation.ErrInvalidIP
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/geolocations/bad-ip", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestGeolocationHandlerNotFound(t *testing.T) {
	mux := NewMux(stubLookupService{
		lookup: func(context.Context, string) (*geolocation.Location, error) {
			return nil, geolocation.ErrNotFound
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/geolocations/1.1.1.1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestGeolocationHandlerInternalError(t *testing.T) {
	mux := NewMux(stubLookupService{
		lookup: func(context.Context, string) (*geolocation.Location, error) {
			return nil, errors.New("boom")
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/geolocations/1.1.1.1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
}

func TestGeolocationHandlerRequiresIPPathSegment(t *testing.T) {
	mux := NewMux(stubLookupService{
		lookup: func(context.Context, string) (*geolocation.Location, error) {
			t.Fatal("lookup should not be called without an ip path segment")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/geolocations/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestWriteJSONSetsContentType(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusCreated, map[string]string{"status": "ok"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("unexpected content type: %q", got)
	}
}
