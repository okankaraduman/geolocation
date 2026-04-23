package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port   int
	DB     DBConfig
	Import ImportConfig
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type ImportConfig struct {
	BatchSize int
	HasHeader bool
}

func Load() Config {
	return Config{
		Port: getInt("APP_PORT", 8080),
		DB: DBConfig{
			Host:     getString("DB_HOST", "localhost"),
			Port:     getInt("DB_PORT", 5432),
			User:     getString("DB_USER", "postgres"),
			Password: getString("DB_PASSWORD", "postgres"),
			Name:     getString("DB_NAME", "geolocation"),
			SSLMode:  getString("DB_SSLMODE", "disable"),
		},
		Import: ImportConfig{
			BatchSize: getInt("IMPORT_BATCH_SIZE", 1000),
			HasHeader: getBool("IMPORT_HAS_HEADER", true),
		},
	}
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode)
}

func getString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return fallback
}
