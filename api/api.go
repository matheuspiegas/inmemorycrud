package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/matheuspiegas/inmemorycrud/store"
)

func contentTypeApplicationJson(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func NewHandler(db *store.Application) http.Handler {
	r := chi.NewMux()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(contentTypeApplicationJson)

	r.Route("/api", func(r chi.Router) {
		r.Post("/users", Insert(db))
		r.Get("/users", FindAll(db))
		r.Get("/users/{id}", FindById(db))
		r.Put("/users/{id}", Update(db))
		r.Delete("/users/{id}", Delete(db))
	})

	return r
}
