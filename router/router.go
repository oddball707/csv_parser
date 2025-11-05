package router

import (
	"github.com/go-chi/chi"
)

func (h *Handler) NewRouter() *chi.Mux {
	router := chi.NewRouter()

	router.Get("/healthz", h.HealthCheckHandler)
	router.Post("/v1/imports", h.ImportClaimsHandler)

	return router
}
