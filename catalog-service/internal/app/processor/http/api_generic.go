package rprocessor

import (
	"net/http"

	"github.com/gorilla/mux"

	rhandler "github.com/bonnyped/catalog-service/internal/app/handler/http"
)

func vGenericRegHealthCheck(r *mux.Router, h rhandler.Health) {
	// TODO: зарегистрируйте GET /health
	// Используйте: reg(r, http.MethodGet, "/health", http.HandlerFunc(h.LastCheck))
	reg(r, http.MethodGet, "/health", h)
}

func handlerNotFound(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func reg(r *mux.Router, g string, s string, h rhandler.Health) {

}
