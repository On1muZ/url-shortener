package http

import (
	"shortener/internal/http/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(urlHandler *handlers.URLHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Post("/api/url", urlHandler.HandleCreate)
	r.Get("/{shortCode}", urlHandler.HandleRedirect)

	return r
}
