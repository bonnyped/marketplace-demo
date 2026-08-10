package main

import (
	"context"
	"log"

	"github.com/bonnyped/order-service/internal/app/config"
	rhealth "github.com/bonnyped/order-service/internal/app/handler/http/health"
	rprocessor "github.com/bonnyped/order-service/internal/app/processor/http"
	rcpostgres "github.com/bonnyped/order-service/internal/app/repository/conn/postgres"
)

func main() {
	config.Load()
	ctx := context.Background()

	cfg := config.Root

	pgClient, err := rcpostgres.NewClient(ctx, cfg.Repository.Postgres)
	if err != nil {
		log.Fatalf("open connection: %s", err)
	}
	log.Printf("Connected to database: order_db\n")
	defer func() {
		_ = pgClient.Close()
	}()
	hh := rhealth.NewHandler()

	p := rprocessor.NewHTTP(hh, cfg.Processor.WebServer)

	if err = p.Serve(); err != nil {
		_ = pgClient.Close()
		//nolint:gocritic // По заданию при ошибке инициализации требуется завершить приложение через log.Fatalf.
		log.Fatalf("start http-processor: %s\n", err)
	}
}
