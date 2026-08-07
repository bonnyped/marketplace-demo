package config

import (
	"io"
	"log"

	"github.com/bonnyped/order-service/internal/app/config/section"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type LoadArgs struct {
	Output          io.Writer `json:"-"`
	EnableSimpleLog bool
}

func createLogger(output io.Writer, flag int) log.Logger {
	return *log.New(output, "order-service", flag)
}

type Config struct {
	Repository section.Repository
	Processor  section.Processor
	Monitor    section.Monitor
}

var Root Config

func Load(args LoadArgs) {
	log := createLogger(args.Output, log.Lshortfile)

	log.Println("Logger initialized with Debug level")

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	if err := envconfig.Process("APP", &Root); err != nil {
		log.Fatalf("failed to load config with error: %s\n", err)
	}
}
