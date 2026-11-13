package http

import (
	"ad-network/demand/internal/app/delivery/http/handler"
	"ad-network/demand/internal/app/delivery/http/mws"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"
	"github.com/go-chi/render"
	"log/slog"
	"net/http"
)

// NewRouter builds the HTTP routes.
func NewRouter(log *slog.Logger, pages []string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.CleanPath)
	r.Use(httplog.RequestLogger(log, &httplog.Options{
		Level:         slog.LevelInfo,
		Schema:        httplog.SchemaOTEL,
		RecoverPanics: false,
	}))
	r.Use(mws.CORS(pages))
	r.NotFound(handler.Error.NotFound)
	r.MethodNotAllowed(handler.Error.NotFound)
	r.Options("/*", func(w http.ResponseWriter, r *http.Request) { render.Status(r, http.StatusOK) })
	r.Head("/*", func(w http.ResponseWriter, r *http.Request) { render.Status(r, http.StatusOK) })
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	//ui := docs.UI()
	//r.Get("/docs/openapi.yaml", handler.DocsSpec)
	//r.Handle("/docs", ui)
	//r.Handle("/docs/*", ui)

	r.Mount("/api", apiV1())

	return r
}

func apiV1() http.Handler {
	r := chi.NewRouter()
	r.Use(render.SetContentType(render.ContentTypeJSON))
	r.Route("/v1", func(r chi.Router) {
		r.Get("/quota", handler.Quota.Reserve)
	})

	return r
}
