package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/dtos"
	"github.com/benianus/gymus-go/internal/helpers"
)

type Middleware struct {
	cfg *config.ApiConfig
}

type MiddlewareFunc func(http.Handler) http.Handler

func NewMiddleware(cfg *config.ApiConfig) *Middleware {
	return &Middleware{
		cfg: cfg,
	}
}

func Chain(final http.Handler, middlewares ...MiddlewareFunc) http.Handler {
	for _, middleware := range middlewares {
		final = middleware(final)
	}
	return final
}

func (m *Middleware) CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

	})
}

func (m *Middleware) RateLimitingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

	})
}

func (m *Middleware) LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info(
			"request",
			"method", r.Method,
			"path", r.URL.Path,
			"time", time.Now(),
		)
		next.ServeHTTP(w, r)
	})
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
		m.cfg.UserId = *userId

		next.ServeHTTP(w, r)
	})
}

func (m *Middleware) AutorizationMiddleware(next http.Handler, role ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		next.ServeHTTP(w, r)
	})
}
