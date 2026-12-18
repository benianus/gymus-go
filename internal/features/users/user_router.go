package users

import (
	"net/http"
)

type AuthRouter struct {
	handler *AuthHandler
}

func NewAuthRouter(
	h *AuthHandler,
) *AuthRouter {
	return &AuthRouter{
		handler: h,
	}
}

func (r *AuthRouter) Router(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", r.handler.handlerLogin)
	mux.HandleFunc("POST /api/auth/register", r.handler.handlerRegister)
	mux.HandleFunc("POST /api/auth/refresh", r.handler.handlerRefresh)
	mux.HandleFunc("POST /api/auth/logout", r.handler.handlerLogout)
}
