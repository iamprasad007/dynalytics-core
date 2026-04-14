package config

import (
	"log"
	"os"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	KeycloakRealm string
	KeycloakURL   string
	ClientID      string
}

func Load() Config {
	cfg := Config{
		DBHost:        os.Getenv("DB_HOST"),
		DBPort:        os.Getenv("DB_PORT"),
		DBUser:        os.Getenv("DB_USER"),
		DBPassword:    os.Getenv("DB_PASSWORD"),
		DBName:        os.Getenv("DB_NAME"),
		KeycloakRealm: os.Getenv("KEYCLOAK_REALM"),
		KeycloakURL:   os.Getenv("KEYCLOAK_URL"),
		ClientID:      os.Getenv("KEYCLOAK_CLIENT_ID"),
	}

	if cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "" {
		log.Fatal("Database env variables missing")
	}

	if cfg.KeycloakRealm == "" || cfg.KeycloakURL == "" {
		log.Fatal("Keycloak env variables missing")
	}

	return cfg
}
