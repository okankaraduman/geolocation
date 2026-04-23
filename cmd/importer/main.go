package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"log"
	"os"

	"example.com/geolocation-starter/internal/config"
	"example.com/geolocation-starter/pkg/geolocation"
	_ "github.com/lib/pq"
)

func main() {
	filePath := flag.String("file", "", "path to CSV file")
	flag.Parse()
	if *filePath == "" {
		log.Fatal("--file is required")
	}

	f, err := os.Open(*filePath)
	if err != nil {
		log.Fatalf("open file: %v", err)
	}
	defer f.Close()

	cfg := config.Load()
	db, err := sql.Open("postgres", cfg.DB.DSN())
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	svc := geolocation.NewImportService(db, cfg.Import.BatchSize, cfg.Import.HasHeader)

	stats, err := svc.Import(context.Background(), f)
	if err != nil {
		log.Fatalf("import failed: %v", err)
	}
	_ = json.NewEncoder(os.Stdout).Encode(stats)
}
