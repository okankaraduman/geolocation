package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	internalapi "example.com/geolocation-starter/internal/api"
	"example.com/geolocation-starter/internal/config"
	"example.com/geolocation-starter/pkg/geolocation"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DB.DSN())
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	svc := geolocation.NewLookupService(db)

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("api listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, internalapi.NewMux(svc)))
}
