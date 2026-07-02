package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	"github.com/bonnyped/catalog-service/internal/app/config/section"
)

type Config struct {
	// TODO: Добавьте секции Repository, Processor, Monitor
	Repository section.Repository
	Processor  section.Processor
	Monitor    section.Monitor
}

var Root Config

func Load() {
	// TODO: Реализуйте загрузку конфигурации
	// 1. Загрузите .env файл (ошибку можно игнорировать)
	_ = godotenv.Load(".env")
	// 2. Спарсите переменные окружения в Root с префиксом "APP"
	err := envconfig.Process("APP", &Root)
	// 3. При ошибке парсинга — log.Fatal
	if err != nil {
		log.Fatal(err.Error())
	}
}
