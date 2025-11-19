package handlerhttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(handler *NumberHandler) http.Handler {
	r := chi.NewRouter()

	// simple routes
	r.Post("/numbers", handler.AddNumber)
	r.Get("/numbers", handler.GetNumbers)

	// health
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return r
}
