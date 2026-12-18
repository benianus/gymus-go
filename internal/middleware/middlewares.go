package middleware

import (
	"log/slog"
	"net/http"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/dtos"
	"github.com/benianus/gymus-go/internal/helpers"
)

type Middleware struct {
	cfg *config.ApiConfig
}

func NewMiddleware(cfg *config.ApiConfig) *Middleware {
	return &Middleware{
		cfg: cfg,
	}
}

func (m *Middleware) AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userId, err := helpers.GetActiveUserId(&r.Header, m.cfg.EnvVar.SecretKey)
		if err != nil {
			slog.Error(err.Error(), "Host", r.Host, "Method", r.Method)
			helpers.ResponseWithError(w, http.StatusUnauthorized, dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			})
			return
		}
		// store the user id in the application
		m.cfg.UserId = userId

		next.ServeHTTP(w, r)
	})
}
