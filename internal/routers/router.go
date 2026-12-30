package routers

import (
	"net/http"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/features/memberships"
	"github.com/benianus/gymus-go/internal/features/reports"
	"github.com/benianus/gymus-go/internal/features/sessions"
	"github.com/benianus/gymus-go/internal/features/store"
	"github.com/benianus/gymus-go/internal/features/users"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/benianus/gymus-go/internal/middleware"
	"github.com/go-playground/validator/v10"
)

func Router(
	cfg *config.ApiConfig,
	mux *http.ServeMux,
	validate *validator.Validate,
	mw *middleware.Middleware,
) {
	userService := users.NewAuthService(cfg)
	userHandler := users.NewAuthHandler(userService, validate)
	userRouter := users.NewAuthRouter(userHandler, mw)

	userRouter.Router(mux)

	// Memberships
	mebershipService := memberships.NewMembershipService(cfg)
	membershipHandler := memberships.NewMembershipHandler(mebershipService, validate)
	membershipRouter := memberships.NewMembershipRouter(membershipHandler, mw)

	membershipRouter.Router(mux)

	// sessions
	sessionService := sessions.NewSessionService(cfg)
	sessionHandler := sessions.NewSessionHandler(sessionService, validate)
	sessionRouter := sessions.NewSessionRouter(sessionHandler, mw)

	sessionRouter.Router(mux)

	// store
	storeService := store.NewStoreService(cfg)
	storeHandler := store.NewStoreHandler(storeService, validate)
	storeRouter := store.NewStoreRouter(storeHandler, mw)

	storeRouter.Route(mux)

	// reports
	reportService := reports.NewReportService(cfg)
	reportHandler := reports.NewReportHandler(reportService, validate)
	reportRouter := reports.NewReportsRouter(reportHandler, mw)

	reportRouter.Router(mux)

	mux.HandleFunc("POST /api/files/upload", helpers.UploadFileHandler)
	mux.HandleFunc("GET /api/files/download/{filename}", helpers.DownloadFileHandler)
	mux.HandleFunc("DELETE /api/files/{filename}", helpers.DeleteFileHandler)
}
