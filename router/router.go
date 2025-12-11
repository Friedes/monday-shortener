package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"

	"mondayshortener/controller"
	appMiddleware "mondayshortener/middleware"
)

func New(h *controller.Handler, jwtSecret string) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(appMiddleware.JWT(jwtSecret))

	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Post("/shorten", h.Shorten)
	r.Get("/info/{short_code}", h.Info)
	r.Get("/{short_code}", h.Redirect)
	r.Put("/{short_code}", h.Update)
	r.Delete("/{short_code}", h.Delete)
	r.Get("/health", h.Health)
	return r
}
