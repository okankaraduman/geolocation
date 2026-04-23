package validator

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"example.com/geolocation-starter/pkg/geolocation/model"
)

type RowResult struct {
	Geolocation      model.Geolocation
	Accepted         bool
	Duplicate        bool
	Invalid          bool
	MissingField     bool
	DiscardReason    string
	DeduplicationKey string
}

func ValidateRecord(record []string) (RowResult, error) {
	if len(record) != 7 {
		return RowResult{Invalid: true, DiscardReason: "malformed_csv"}, fmt.Errorf("expected 7 columns, got %d", len(record))
	}
	for i := range record {
		record[i] = strings.TrimSpace(record[i])
	}
	if record[0] == "" {
		return RowResult{MissingField: true, DiscardReason: "missing_ip_address"}, nil
	}
	parsed := net.ParseIP(record[0])
	if parsed == nil || parsed.To4() == nil {
		return RowResult{Invalid: true, DiscardReason: "invalid_ip_address"}, nil
	}
	v4 := parsed.To4()
	ipAddress := uint32(v4[0])<<24 | uint32(v4[1])<<16 | uint32(v4[2])<<8 | uint32(v4[3])

	latitude, err := strconv.ParseFloat(record[4], 64)
	if err != nil {
		return RowResult{Invalid: true, DiscardReason: "invalid_latitude"}, nil
	}
	longitude, err := strconv.ParseFloat(record[5], 64)
	if err != nil {
		return RowResult{Invalid: true, DiscardReason: "invalid_longitude"}, nil
	}

	cc := strings.ToUpper(record[1])
	if cc != "" && len(cc) != 2 {
		cc = ""
	}
	geo := model.Geolocation{
		IPAddress:    ipAddress,
		CountryCode:  cc,
		CountryName:  record[2],
		CityName:     record[3],
		Latitude:     latitude,
		Longitude:    longitude,
		MysteryValue: record[6],
	}
	key := fmt.Sprintf("%d|%s|%s|%s|%f|%f|%s", geo.IPAddress, geo.CountryCode, geo.CountryName, geo.CityName, geo.Latitude, geo.Longitude, geo.MysteryValue)
	return RowResult{Geolocation: geo, Accepted: true, DeduplicationKey: key}, nil
}
