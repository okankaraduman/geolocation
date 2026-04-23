package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"example.com/geolocation-starter/pkg/geolocation"
)

type LookupService interface {
	LookupByIP(ctx context.Context, ip string) (*geolocation.Location, error)
}

func NewMux(svc LookupService) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/geolocations/{ip}", geolocationHandler(svc))
	return mux
}

func geolocationHandler(svc LookupService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := r.PathValue("ip")
		loc, err := svc.LookupByIP(r.Context(), ip)
		if err != nil {
			switch {
			case errors.Is(err, geolocation.ErrInvalidIP):
				writeError(w, http.StatusBadRequest, "invalid_ip", err.Error())
			case errors.Is(err, geolocation.ErrNotFound):
				writeError(w, http.StatusNotFound, "not_found", "geolocation not found for IP")
			default:
				writeError(w, http.StatusInternalServerError, "internal_error", "unexpected error")
			}
			return
		}
		writeJSON(w, http.StatusOK, dataResponse{Data: loc})
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	resp := errorResponse{}
	resp.Error.Code = code
	resp.Error.Message = message
	writeJSON(w, status, resp)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
