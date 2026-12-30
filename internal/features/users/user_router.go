package users

import (
	"net/http"

	"github.com/benianus/gymus-go/internal/middleware"
)

type AuthRouter struct {
	handler *AuthHandler
	mw      *middleware.Middleware
}

func NewAuthRouter(
	h *AuthHandler,
	mw *middleware.Middleware,
) *AuthRouter {
	return &AuthRouter{
		handler: h,
		mw:      mw,
	}
}

func (r *AuthRouter) Router(mux *http.ServeMux) {
	mux.HandleFunc(
		"POST /api/auth/login",
		r.handler.handlerLogin,
	)
	mux.HandleFunc(
		"POST /api/auth/register",
		r.handler.handlerRegister,
	)
	mux.Handle(
		"POST /api/auth/refresh",
		middleware.Chain(
			http.HandlerFunc(r.handler.handlerRefresh),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"POST /api/auth/logout",
		middleware.Chain(
			http.HandlerFunc(r.handler.handlerLogout),
			r.mw.AuthenticationMiddleware,
		),
	)
}
