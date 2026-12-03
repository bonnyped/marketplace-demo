package builder

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"sync"
	"syscall"

	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gorilla/mux/otelmux"

	"github.com/bonnyped/catalog-service/internal/app/config"
	"github.com/bonnyped/catalog-service/internal/app/constant"
	ghcatalogv1 "github.com/bonnyped/catalog-service/internal/app/handler/grpc/catalog/v1"
	rhandler "github.com/bonnyped/catalog-service/internal/app/handler/http"
	hcategory "github.com/bonnyped/catalog-service/internal/app/handler/http/category"
	rhealth "github.com/bonnyped/catalog-service/internal/app/handler/http/health"
	hproduct "github.com/bonnyped/catalog-service/internal/app/handler/http/product"
	"github.com/bonnyped/catalog-service/internal/app/processor"
	pgateway "github.com/bonnyped/catalog-service/internal/app/processor/gateway"
	pgrpc "github.com/bonnyped/catalog-service/internal/app/processor/grpc"
	rprocessor "github.com/bonnyped/catalog-service/internal/app/processor/http"
	mmonitor "github.com/bonnyped/catalog-service/internal/app/processor/monitor"
	pprocessor "github.com/bonnyped/catalog-service/internal/app/processor/other"
	"github.com/bonnyped/catalog-service/internal/app/repository"
	pcategory "github.com/bonnyped/catalog-service/internal/app/repository/category"
	rcpostgres "github.com/bonnyped/catalog-service/internal/app/repository/conn/postgres"
	pproduct "github.com/bonnyped/catalog-service/internal/app/repository/product"
	"github.com/bonnyped/catalog-service/internal/app/service"
	scategory "github.com/bonnyped/catalog-service/internal/app/service/category"
	sproduct "github.com/bonnyped/catalog-service/internal/app/service/product"
	"github.com/bonnyped/catalog-service/internal/app/util"
	catalogv1 "github.com/bonnyped/catalog-service/internal/pkg/grpc/gen/catalog/v1"
	"github.com/bonnyped/catalog-service/internal/pkg/http/httph"
)

type Builder struct {
	cCtx *cli.Context
	ctx  context.Context
	wg   sync.WaitGroup
	err  error
	cfg  config.Config

	chErrors chan error

	connPostgres *rcpostgres.Client

	categoryRepo repository.Category
	productRepo  repository.Product

	categoryService service.Category
	productService  service.Product

	healthHandler    rhandler.Health
	categoryHandler  rhandler.Category
	productHandler   rhandler.Product
	catalogV1Handler catalogv1.CatalogServiceServer

	processors  []processor.Processor
	middlewares []httph.Middleware
}

func NewBuilder(cCtx *cli.Context) *Builder {
	b := Builder{
		cCtx:     cCtx,
		chErrors: make(chan error, 4096),
	}

	ctx, cancel := context.WithCancel(context.Background())
	b.ctx = ctx
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	go b.waitForSignal(sig, cancel)

	go b.printErrors()

	b.healthHandler = rhealth.NewHandler()

	return &b
}

func (b *Builder) BuildConfig() {
	b.exec(func(b *Builder) {
		b.buildConfig()
	})
}

func (b *Builder) Run() {
	if b.ctx.Err() != nil {
		log.Info().Msg("Shutdown during initialization")
		return
	}
	if b.err != nil {
		log.Fatal().Err(b.err).Msg("Failed to initialize application")
	}
	log.Info().Msg("Application initialized")
	defer log.Info().Msg("Application completed")

	for _, proc := range b.processors {
		proc.StartAsync(b.ctx, &b.wg)
	}

	b.wg.Wait()
}

// //////////////////////////////////////////////////////////////////////////////
// /// REPOSITORY CONNECTIONS ///////////////////////////////////////////////////
// //////////////////////////////////////////////////////////////////////////////

func (b *Builder) BuildRepoConnPostgres() {
	b.exec(func(b *Builder) {
		connPostgres, err := rcpostgres.NewClient(b.ctx, b.cfg.Repository.Postgres)
		if err != nil {
			b.err = err
			return
		}
		b.connPostgres = connPostgres
	})
}

func (b *Builder) BuildRepoConnMigrator() {
	if b.connPostgres == nil {
		return
	} else {
		b.exec(func(b *Builder) {
			b.processors = append(b.processors, pprocessor.NewMigrator(b.connPostgres))
		}, b.connPostgres)
	}
}

// //////////////////////////////////////////////////////////////////////////////
// /// REPOSITORIES /////////////////////////////////////////////////////////////
// //////////////////////////////////////////////////////////////////////////////

func (b *Builder) BuildRepoCategory() {
	b.exec(func(b *Builder) {
		b.categoryRepo = pcategory.NewRepoFromPostgres(b.connPostgres)
	}, b.connPostgres)
}

func (b *Builder) BuildRepoProduct() {
	b.exec(func(b *Builder) {
		b.productRepo = pproduct.NewRepoFromPostgres(b.connPostgres)
	}, b.connPostgres)
}

// //////////////////////////////////////////////////////////////////////////////
// /// SERVICES /////////////////////////////////////////////////////////////////
// //////////////////////////////////////////////////////////////////////////////

func (b *Builder) BuildServiceCategory() {
	b.exec(func(b *Builder) {
		b.categoryService = scategory.NewService(b.categoryRepo, b.productRepo)
	}, b.categoryRepo, b.productRepo)
}

func (b *Builder) BuildServiceProduct() {
	b.exec(func(b *Builder) {
		b.productService = sproduct.NewService(b.productRepo, b.categoryRepo)
	}, b.productRepo, b.categoryRepo)
}

////////////////////////////////////////////////////////////////////////////////
///// HANDLERS /////////////////////////////////////////////////////////////////
////////////////////////////////////////////////////////////////////////////////

func (b *Builder) BuildHandlerHttpCategory() {
	b.exec(func(b *Builder) {
		b.categoryHandler = hcategory.NewHandler(b.categoryService)
	}, b.categoryService)
}

func (b *Builder) BuildHandlerHttpProduct() {
	b.exec(func(b *Builder) {
		b.productHandler = hproduct.NewHandler(b.productService)
	}, b.productService)
}

func (b *Builder) BuildHandlerGrpcCatalogV1() {
	b.exec(func(b *Builder) {
		b.catalogV1Handler = ghcatalogv1.NewHandler(b.productService)
	}, b.productService)
}

////////////////////////////////////////////////////////////////////////////////
///// PROCESSORS ///////////////////////////////////////////////////////////////
////////////////////////////////////////////////////////////////////////////////

func (b *Builder) BuildProcHttp() {
	b.exec(func(b *Builder) {
		b.processors = append(b.processors,
			rprocessor.NewHTTP(b.healthHandler,
				b.categoryHandler,
				b.productHandler,
				b.cfg.Processor.WebServer,
				b.middlewares))
	}, b.healthHandler)
}

func (b *Builder) BuildProcGrpc() {
	b.exec(func(b *Builder) {
		b.processors = append(b.processors,
			pgrpc.NewGRPC(b.catalogV1Handler,
				b.cfg.Processor.Grpc))
	}, b.catalogV1Handler)
}

func (b *Builder) BuildProcGateway() {
	b.exec(func(b *Builder) {
		b.processors = append(b.processors, pgateway.NewGateway(b.cfg.Processor.Gateway,
			b.cfg.Processor.Grpc))
	})
}

func (b *Builder) BuildMonitorOpenTelemetry() {
	cfg := b.cfg.Monitor.OpenTelemetry
	if !cfg.Enabled {
		log.Warn().Msg("OpenTelemetry is disabled by config")
		return
	}

	b.exec(func(b *Builder) {
		proc, err := mmonitor.NewOpenTelemetryController(b.ctx, b.cfg.Monitor.Environment, cfg)
		if err != nil {
			b.err = fmt.Errorf("init OpenTelemetry: %w", err)
			return
		}
		b.processors = append(b.processors, proc)
		b.middlewares = append(b.middlewares, otelmux.Middleware(
			constant.AppName,
			otelmux.WithFilter(func(r *http.Request) bool { return !util.IsFilteredHttpRoute(r) }),
		))
	})
}

// //////////////////////////////////////////////////////////////////////////////
// /// PRIVATE //////////////////////////////////////////////////////////////////
// //////////////////////////////////////////////////////////////////////////////

func (b *Builder) buildConfig() {
	config.Load(config.LoadArgs{
		Output:          b.cCtx.App.Writer,
		EnableSimpleLog: b.cCtx.Bool("no-json"),
	})

	b.cfg = config.Root
}

func (b *Builder) exec(cb func(b *Builder), requiredArgs ...any) {
	if b.err != nil || b.ctx.Err() != nil {
		return
	}

	for i, requiredArg := range requiredArgs {
		rv := reflect.ValueOf(requiredArg)
		if !rv.IsValid() {
			b.err = fmt.Errorf("BUG: required argument #%d is nil (check dependencies)", i)
			return
		}
		if rv.Type().Kind() == reflect.Struct || !rv.IsZero() {
			continue
		}
		b.err = fmt.Errorf("BUG: required %s, but empty", rv.Type().String())
		return
	}

	cb(b)
}

func (b *Builder) waitForSignal(sig chan os.Signal, cancelFunc func()) {
	log.Info().Str("signal", (<-sig).String()).Msg("Shutdown is requested")
	cancelFunc()
}

func (b *Builder) printErrors() {
	for err := range b.chErrors {
		log.Error().Err(err).Msg("Got new error")
	}
}
