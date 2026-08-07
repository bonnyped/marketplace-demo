package rprocessor

import (
	"fmt"
	"log"
	"net/http"

	"github.com/bonnyped/order-service/internal/app/config/section"
	rhandler "github.com/bonnyped/order-service/internal/app/handler/http"
	"github.com/gin-gonic/gin"
)

type httpProc struct {
	server http.Server
	addr   string
}

func NewHTTP(hHealth rhandler.Health, cfg section.ProcessorWebServer) *httpProc {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.NoRoute(handleNotFound)
	vGenericRegHealthCheck(r, hHealth)
	for _, route := range r.Routes() {
		log.Printf("Route registered: %s %s\n", route.Method, route.Path)
	}

	p := httpProc{addr: fmt.Sprintf(":%d", cfg.ListenPort)}
	p.server.Addr = p.addr
	p.server.Handler = r

	return &p
}

func (p *httpProc) Serve() error {
	log.Printf("Starting HTTP server on %s", p.addr)
	return p.server.ListenAndServe()
}
