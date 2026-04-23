package model

import "time"

type Geolocation struct {
	ID           int64
	IPAddress    uint32
	CountryCode  string
	CountryName  string
	CityName     string
	Latitude     float64
	Longitude    float64
	MysteryValue string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Location struct {
	IP           string  `json:"ip"`
	CountryCode  string  `json:"country_code,omitempty"`
	Country      string  `json:"country,omitempty"`
	City         string  `json:"city,omitempty"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	MysteryValue string  `json:"mystery_value"`
}

type ImportStats struct {
	StartedAt        time.Time     `json:"started_at"`
	FinishedAt       time.Time     `json:"finished_at"`
	Elapsed          time.Duration `json:"elapsed"`
	TotalRows        int           `json:"total_rows"`
	AcceptedRows     int           `json:"accepted_rows"`
	DiscardedRows    int           `json:"discarded_rows"`
	DuplicateRows    int           `json:"duplicate_rows"`
	InvalidRows      int           `json:"invalid_rows"`
	MissingFieldRows int           `json:"missing_field_rows"`
}
