package config

import (
	"log"

	"github.com/bonnyped/order-service/internal/app/config/section"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Repository section.Repository
	Processor  section.Processor
	Monitor    section.Monitor
}

var Root Config

func Load() {
	log.Println("Logger initialized with Debug level")

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	if err := envconfig.Process("APP", &Root); err != nil {
		log.Fatalf("failed to load config with error: %s\n", err)
	}
}
