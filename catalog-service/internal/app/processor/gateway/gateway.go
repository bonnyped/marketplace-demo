package pgateway

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/bonnyped/catalog-service/internal/app/config/section"
	"github.com/bonnyped/catalog-service/internal/app/processor"
	catalogv1 "github.com/bonnyped/catalog-service/internal/pkg/grpc/gen/catalog/v1"
)

const (
	gatewayReadHeaderTimeout = 5 * time.Second
	gatewayReadTimeout       = 30 * time.Second
	gatewayWriteTimeout      = 30 * time.Second
	gatewayIdleTimeout       = 120 * time.Second
	gatewayShutdownTimeout   = 5 * time.Second
)

type gatewayProc struct {
	server   http.Server
	addr     string
	grpcAddr string
}

func NewGateway(
	cfgGateway section.ProcessorGateway,
	cfgGrpc section.ProcessorGrpc,
) processor.Processor {
	return &gatewayProc{
		server: http.Server{
			ReadTimeout:       gatewayReadTimeout,
			ReadHeaderTimeout: gatewayReadHeaderTimeout,
			WriteTimeout:      gatewayWriteTimeout,
			IdleTimeout:       gatewayIdleTimeout,
		},
		addr:     fmt.Sprintf(":%d", cfgGateway.ListenPort),
		grpcAddr: net.JoinHostPort("localhost", strconv.Itoa(int(cfgGrpc.ListenPort))),
	}
}

func (p *gatewayProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	var err error
	mux := runtime.NewServeMux()
	opts := grpc.WithTransportCredentials(insecure.NewCredentials())

	if err = catalogv1.RegisterCatalogServiceHandlerFromEndpoint(ctx, mux, p.grpcAddr, []grpc.DialOption{opts}); err != nil {
		log.Fatal().Msg("gateway register fail")
		return
	}
	p.server.Handler = mux

	lc := net.ListenConfig{}

	listener, err := lc.Listen(ctx, "tcp", p.addr)
	if err != nil {
		log.Fatal().Msg("failed to start listener")
		return
	}
	log.Info().Str("listen_addr", p.addr).Msg("Listening of TCP addr for Gateway server has been started")

	wg.Go(func() {
		_ = p.server.Serve(listener)
	})

	processor.WatchForShutdown(ctx, wg, listener)
	processor.WatchForShutdown(ctx,
		wg,
		processor.NewCloserContextFunc(p.server.Shutdown,
			context.Background(),
			gatewayShutdownTimeout))
}
