package service

import (
	"context"
	"errors"
	"net"

	"example.com/geolocation-starter/pkg/geolocation/model"
	"example.com/geolocation-starter/pkg/geolocation/repository"
)

var ErrInvalidIP = errors.New("invalid IPv4 address")

type GeoService struct{ repo repository.Repository }

func New(repo repository.Repository) *GeoService { return &GeoService{repo: repo} }

func IPv4ToUint32(ip string) (uint32, error) {
	parsed := net.ParseIP(ip)
	if parsed == nil || parsed.To4() == nil {
		return 0, ErrInvalidIP
	}
	v4 := parsed.To4()
	return uint32(v4[0])<<24 | uint32(v4[1])<<16 | uint32(v4[2])<<8 | uint32(v4[3]), nil
}

func (s *GeoService) LookupByIP(ctx context.Context, ip string) (*model.Location, error) {
	ipInt, err := IPv4ToUint32(ip)
	if err != nil {
		return nil, err
	}
	row, err := s.repo.FindByIP(ctx, ipInt)
	if err != nil {
		return nil, err
	}
	return &model.Location{
		IP:           ip,
		CountryCode:  row.CountryCode,
		Country:      row.CountryName,
		City:         row.CityName,
		Latitude:     row.Latitude,
		Longitude:    row.Longitude,
		MysteryValue: row.MysteryValue,
	}, nil
}
