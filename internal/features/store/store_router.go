package store

import (
	"net/http"
)

type StoreRouter struct {
	handler *StoreHandler
}

func NewStoreRouter(h *StoreHandler) *StoreRouter {
	return &StoreRouter{
		handler: h,
	}
}

func (r *StoreRouter) Route(mux *http.ServeMux) {
	// mux.HandleFunc("GET /api/products", r)
	// mux.HandleFunc("GET /api/products", r)
}
