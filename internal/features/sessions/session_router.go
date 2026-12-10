package sessions

import (
	"net/http"
)

type SessionRouter struct {
	handler *SessionHandler
}

func NewSessionRouter(h *SessionHandler) *SessionRouter {
	return &SessionRouter{
		handler: h,
	}
}

func (r *SessionRouter) Router(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/sessions", r.handler.getAllSessions)
	mux.HandleFunc("POST /api/sessions", r.handler.createSession)
}
