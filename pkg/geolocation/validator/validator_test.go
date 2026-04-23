package validator

import "testing"

func TestValidateRecordValidRow(t *testing.T) {
	record := []string{
		"200.106.141.15",
		"si",
		"Nepal",
		"DuBuquemouth",
		"-84.87503094689836",
		"7.206435933364332",
		"7823011346",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Accepted {
		t.Fatalf("expected accepted row, got %+v", result)
	}
	if result.Geolocation.CountryCode != "SI" {
		t.Fatalf("expected uppercased country code, got %q", result.Geolocation.CountryCode)
	}
	if result.Geolocation.CityName != "DuBuquemouth" {
		t.Fatalf("unexpected city: %q", result.Geolocation.CityName)
	}
}

func TestValidateRecordMissingIP(t *testing.T) {
	record := []string{
		"",
		"PY",
		"Falkland Islands (Malvinas)",
		"",
		"75.41685191518815",
		"-144.6943217219469",
		"0",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.MissingField || result.DiscardReason != "missing_ip_address" {
		t.Fatalf("expected missing ip result, got %+v", result)
	}
}

func TestValidateRecordInvalidIP(t *testing.T) {
	record := []string{
		"bad-ip",
		"GB",
		"United Kingdom",
		"London",
		"51.5074",
		"-0.1278",
		"10",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Invalid || result.DiscardReason != "invalid_ip_address" {
		t.Fatalf("expected invalid ip result, got %+v", result)
	}
}

func TestValidateRecordRejectsNonIPv4Address(t *testing.T) {
	record := []string{
		"2001:db8::1",
		"GB",
		"United Kingdom",
		"London",
		"51.5074",
		"-0.1278",
		"10",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Invalid || result.DiscardReason != "invalid_ip_address" {
		t.Fatalf("expected invalid non-ipv4 result, got %+v", result)
	}
}

func TestValidateRecordInvalidLatitude(t *testing.T) {
	record := []string{
		"200.106.141.15",
		"SI",
		"Nepal",
		"DuBuquemouth",
		"not-a-float",
		"7.206435933364332",
		"7823011346",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Invalid || result.DiscardReason != "invalid_latitude" {
		t.Fatalf("expected invalid latitude result, got %+v", result)
	}
}

func TestValidateRecordInvalidLongitude(t *testing.T) {
	record := []string{
		"200.106.141.15",
		"SI",
		"Nepal",
		"DuBuquemouth",
		"-84.87503094689836",
		"not-a-float",
		"7823011346",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Invalid || result.DiscardReason != "invalid_longitude" {
		t.Fatalf("expected invalid longitude result, got %+v", result)
	}
}

func TestValidateRecordInvalidCountryCodeIsCleared(t *testing.T) {
	record := []string{
		"200.106.141.15",
		"LONG",
		"Nepal",
		"DuBuquemouth",
		"-84.87503094689836",
		"7.206435933364332",
		"7823011346",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Accepted {
		t.Fatalf("expected accepted row, got %+v", result)
	}
	if result.Geolocation.CountryCode != "" {
		t.Fatalf("expected invalid country code to be cleared, got %q", result.Geolocation.CountryCode)
	}
}

func TestValidateRecordAcceptsOpaqueMysteryValue(t *testing.T) {
	record := []string{
		"200.106.141.15",
		"SI",
		"Nepal",
		"DuBuquemouth",
		"-84.87503094689836",
		"7.206435933364332",
		"opaque-value",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Accepted {
		t.Fatalf("expected accepted row, got %+v", result)
	}
}

func TestValidateRecordTrimsWhitespace(t *testing.T) {
	record := []string{
		" 200.106.141.15 ",
		" si ",
		" Nepal ",
		" DuBuquemouth ",
		" -84.87503094689836 ",
		" 7.206435933364332 ",
		" opaque-value ",
	}

	result, err := ValidateRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Accepted {
		t.Fatalf("expected accepted row, got %+v", result)
	}
	if result.Geolocation.CountryCode != "SI" {
		t.Fatalf("expected trimmed uppercase country code, got %q", result.Geolocation.CountryCode)
	}
	if result.Geolocation.CountryName != "Nepal" || result.Geolocation.CityName != "DuBuquemouth" {
		t.Fatalf("expected trimmed text fields, got %+v", result.Geolocation)
	}
}

func TestValidateRecordMalformedColumnCount(t *testing.T) {
	record := []string{"200.106.141.15", "SI"}

	result, err := ValidateRecord(record)
	if err == nil {
		t.Fatal("expected malformed csv error")
	}
	if !result.Invalid || result.DiscardReason != "malformed_csv" {
		t.Fatalf("expected malformed csv result, got %+v", result)
	}
}
