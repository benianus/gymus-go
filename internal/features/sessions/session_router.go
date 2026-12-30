package sessions

import (
	"net/http"

	"github.com/benianus/gymus-go/internal/middleware"
)

type SessionRouter struct {
	handler *SessionHandler
	mw      *middleware.Middleware
}

func NewSessionRouter(h *SessionHandler, mw *middleware.Middleware) *SessionRouter {
	return &SessionRouter{
		handler: h,
		mw:      mw,
	}
}

func (r *SessionRouter) Router(mux *http.ServeMux) {
	mux.Handle(
		"GET /api/sessions",
		middleware.Chain(
			http.HandlerFunc(r.handler.getAllSessions),
			r.mw.AuthenticationMiddleware,
		),
	)
	mux.Handle(
		"POST /api/sessions",
		middleware.Chain(
			http.HandlerFunc(r.handler.createSession),
			r.mw.AuthenticationMiddleware,
		),
	)
}
