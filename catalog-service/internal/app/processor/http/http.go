package rprocessor

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"

	"github.com/bonnyped/catalog-service/internal/app/config/section"
	rhandler "github.com/bonnyped/catalog-service/internal/app/handler/http"
	"github.com/bonnyped/catalog-service/internal/app/processor"
	"github.com/bonnyped/catalog-service/internal/app/util"
	"github.com/bonnyped/catalog-service/internal/pkg/http/httph"
	"github.com/bonnyped/catalog-service/internal/pkg/http/mzerolog"
)

type httpProc struct {
	server http.Server
	addr   string
}

func NewHTTP(
	hHealth rhandler.Health,
	hCategory rhandler.Category,
	hProduct rhandler.Product,
	cfg section.ProcessorWebServer,
	middlewares []httph.Middleware,
) processor.Processor {
	r := mux.NewRouter()
	r.NotFoundHandler = http.HandlerFunc(handlerNotFound)

	r.Use(middlewaresToGorilla(middlewares)...)

	r.Use(
		httph.NewErrorMiddleware(),
		mzerolog.NewMiddleware(
			mzerolog.WithSkipper(util.IsFilteredHttpRoute),
		),
	)

	vGenericRegHealthCheck(r, hHealth)
	vGenericRegPprof(r)

	rV1 := r.PathPrefix("/v1").Subrouter()
	v1RegCategoryHandler(rV1, hCategory)
	v1RegProductHandler(rV1, hProduct)

	_ = r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()

		log.Info().
			Str("path", path).
			Strs("methods", methods).
			Msg("Route registered")

		return nil
	})

	p := httpProc{addr: fmt.Sprintf(":%d", cfg.ListenPort)}
	p.server.Handler = r

	return &p
}

func (p *httpProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	lc := net.ListenConfig{}
	listener, err := lc.Listen(ctx, "tcp", p.addr)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to start listener")
	}
	log.Info().Str("listen_addr", p.addr).Msg("Listening of TCP addr for HTTP server has been started")

	go p.serve(listener)

	processor.WatchForShutdown(ctx, wg, processor.CloserFunc(listener.Close))
	processor.WatchForShutdown(ctx, wg, processor.NewCloserContextFunc(func(ctx context.Context) error {
		return p.server.Shutdown(ctx)
	}, context.Background(), time.Second*5))
}

func (p *httpProc) serve(l net.Listener) {
	_ = p.server.Serve(l)
}
