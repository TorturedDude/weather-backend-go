package api

import (
	"github.com/go-chi/chi/v5"
	"net/http"
)

type weatherResource struct{}

func (wr weatherResource) Routes() chi.Router {
	r := chi.NewRouter()

	r.Route("/{city}", func(r chi.Router) {
		r.Get("/", wr.Get)
	})

	return r
}

func (wr weatherResource) Get(w http.ResponseWriter, r *http.Request) {
	cityName := chi.URLParam(r, "city")

	w.Write([]byte("weather get for city: " + cityName))
}
