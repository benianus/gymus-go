package sessions

import (
	"net/http"

	"github.com/go-playground/validator/v10"
)

type SessionHandler struct {
	service  *SessionService
	validate *validator.Validate
}

func NewSessionHandler(s *SessionService, v *validator.Validate) *SessionHandler {
	return &SessionHandler{
		service:  s,
		validate: v,
	}
}

func (h *SessionHandler) getAllSessions(w http.ResponseWriter, r *http.Request) {}

func (h *SessionHandler) createSession(w http.ResponseWriter, r *http.Request) {}
