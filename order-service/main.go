package main

import (
	"context"
	"log"
	"os"

	"github.com/bonnyped/order-service/internal/app/config"
	rhealth "github.com/bonnyped/order-service/internal/app/handler/http/health"
	rprocessor "github.com/bonnyped/order-service/internal/app/processor/http"
	rcpostgres "github.com/bonnyped/order-service/internal/app/repository/conn/postgres"
)

func main() {
	config.Load(config.LoadArgs{
		Output: os.Stdout,
	})
	ctx := context.Background()

	cfg := config.Root

	sqlDB, err := rcpostgres.NewClient(ctx, cfg.Repository.Postgres)
	if err != nil {
		log.Fatalf("open connection: %s", err)
	}
	log.Printf("success connection with timeout: %s\n", sqlDB.DB().DefaultContextTimeout)
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("close connection: %s", err)
		}
	}()

	hh := rhealth.NewHandler()

	p := rprocessor.NewHTTP(hh, cfg.Processor.WebServer)

	if err = p.Serve(); err != nil {
		log.Printf("start http-processor: %s\n", err)
		return
	}
}
