# Geolocation Service

This project contains:
- a reusable geolocation library exposed through [`pkg/geolocation`](/Users/okankaraduman/Desktop/geolocation/pkg/geolocation/geolocation.go:1)
- a CSV importer CLI in [`cmd/importer`](/Users/okankaraduman/Desktop/geolocation/cmd/importer)
- a REST API in [`cmd/api`](/Users/okankaraduman/Desktop/geolocation/cmd/api)

The library packages the two main use cases from the task:
- import CSV geolocation data into PostgreSQL
- access stored geolocation data by IP

The HTTP transport lives in [`internal/api`](/Users/okankaraduman/Desktop/geolocation/internal/api/http.go:1), so `cmd/*` stays as thin bootstrap code.

## Data Format

The CSV format is:

`ip_address,country_code,country,city,latitude,longitude,mystery_value`

The database table is [`geolocations`](/Users/okankaraduman/Desktop/geolocation/db/migrations/20260422151546_create-geolocations.up.sql:1).

Key schema choices:
- `ip_address` is stored as a numeric IPv4 value
- `ip_address` is unique
- there is an index on `ip_address` for efficient exact-IP lookups
- repeated imports upsert by `ip_address`

## Import Rules

The importer sanitizes input by:
- trimming whitespace
- rejecting malformed rows
- rejecting missing `ip_address`
- rejecting invalid IPv4 addresses
- rejecting invalid `latitude` or `longitude`
- uppercasing valid `country_code` values
- clearing invalid `country_code` values instead of rejecting the whole row
- discarding exact duplicate rows within the same import file

At the end of the import, it returns statistics including elapsed time and accepted/discarded row counts.

## API

Endpoint:

`GET /v1/geolocations/{ip}`

Example response:

```json
{
  "data": {
    "ip": "200.106.141.15",
    "country_code": "SI",
    "country": "Nepal",
    "city": "DuBuquemouth",
    "latitude": -84.87503094689836,
    "longitude": 7.206435933364332,
    "mystery_value": "7823011346"
  }
}
```

Responses:
- `200` when the IP exists
- `400` for invalid IP input
- `404` when the IP is not found
- `500` for unexpected server-side failures

For `500` responses, the API does not return the specific internal error details to the client. That is intentional for this public-facing service. If this were an internal-only service, returning the exact error to the client would be a reasonable tradeoff.

## Configuration

Configuration is externalized through environment variables in [`internal/config/config.go`](/Users/okankaraduman/Desktop/geolocation/internal/config/config.go:1).

Supported variables:
- `DB_HOST` default `localhost`
- `DB_PORT` default `5432`
- `DB_USER` default `postgres`
- `DB_PASSWORD` default `postgres`
- `DB_NAME` default `geolocation`
- `DB_SSLMODE` default `disable`
- `APP_PORT` default `8080`
- `IMPORT_BATCH_SIZE` default `1000`
- `IMPORT_HAS_HEADER` default `true`

This means the importer and API can be pointed at a different database without changing code.

## Run Locally

```bash
make up
make migrate

DB_HOST=localhost \
DB_PORT=5432 \
DB_USER=postgres \
DB_PASSWORD=postgres \
DB_NAME=geolocation \
DB_SSLMODE=disable \
IMPORT_HAS_HEADER=true \
go run ./cmd/importer --file ./data/data_dump.csv

go run ./cmd/api
```

Test:

```bash
curl http://localhost:8080/v1/geolocations/200.106.141.15
```

If port `8080` is already in use:

```bash
APP_PORT=8081 go run ./cmd/api
```

## Testing

The project includes:
- unit tests for config, validator, and service logic
- importer tests
- API handler tests
- repository integration tests against PostgreSQL

Current total coverage is around `70%`.

## Design Decisions

- The dataset is modeled as exact-IP records because the input format provides a single `ip_address` field.
- `mystery_value` is stored as a string and preserved as-is. The field is part of the input format, but its meaning is unknown, so the implementation avoids inventing semantics or coercing it into a numeric type.
- The database keeps `ip_address` unique and indexed. This matches the exact-IP data model and supports fast lookup for `GET /v1/geolocations/{ip}`.
- The importer uses batch inserts instead of inserting one row at a time to reduce database round-trips and make larger imports more efficient.
- Schema migration is kept as an explicit setup step instead of being triggered automatically by the importer or API. This keeps schema lifecycle separate from runtime behavior and avoids surprising schema changes during normal application execution.
- The higher-value logic lives in the reusable library packages, not in `cmd/*`.

## Questions And Assumptions

- I modeled the dataset as exact-IP records based on the provided CSV format.
- I used a numeric IPv4 storage model for `ip_address`, so the current implementation supports IPv4 lookup with that schema choice.
- I assumed `mystery_value` should be preserved exactly as provided rather than interpreted, because the field exists in the input but its meaning is unspecified.
- I assumed duplicate rows within the same import file should be discarded, while repeated imports for the same `ip_address` should update the stored record.
