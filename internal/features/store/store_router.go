package store

import (
	"net/http"

	"github.com/benianus/gymus-go/internal/middleware"
)

type StoreRouter struct {
	handler *StoreHandler
	mw      *middleware.Middleware
}

func NewStoreRouter(h *StoreHandler, mw *middleware.Middleware) *StoreRouter {
	return &StoreRouter{
		handler: h,
		mw:      mw,
	}
}

func (r *StoreRouter) Route(mux *http.ServeMux) {
	mux.Handle(
		"GET /api/products",
		middleware.Chain(
			http.HandlerFunc(r.handler.GetAllProducts),
			r.mw.AuthenticationMiddleware,
		),
	)

	mux.Handle(
		"GET /api/products/{productId}",
		middleware.Chain(
			http.HandlerFunc(r.handler.GetProduct),
			r.mw.AuthenticationMiddleware,
		),
	)

	mux.Handle(
		"POST /api/products",
		middleware.Chain(
			http.HandlerFunc(r.handler.CreateNewProduct),
			r.mw.AuthenticationMiddleware,
		),
	)

	mux.Handle(
		"POST /api/products/{productId}/sales",
		middleware.Chain(
			http.HandlerFunc(r.handler.CreateNewSale),
			r.mw.AuthenticationMiddleware,
		),
	)

	mux.Handle(
		"PUT /api/products/{productId}",
		middleware.Chain(
			http.HandlerFunc(r.handler.UpdateProduct),
			r.mw.AuthenticationMiddleware,
		),
	)

	mux.Handle(
		"DELETE /api/products/{productId}",
		middleware.Chain(
			http.HandlerFunc(r.handler.DeleteProduct),
			r.mw.AuthenticationMiddleware,
		),
	)
}
