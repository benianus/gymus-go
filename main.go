package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/middleware"
	"github.com/benianus/gymus-go/internal/routers"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// initialize single instance of validator
	validate := validator.New(validator.WithRequiredStructEnabled())

	cfg := &config.ApiConfig{}

	/**
	 * load environment variables
	 */
	if err := cfg.LoadEnvVariables(); err != nil {
		log.Fatal(err)
		return
	}

	/**
	 * initialize database
	 */
	db, err := cfg.LoadDatabase()
	if err != nil {
		log.Fatal(err)
		return
	}
	defer db.Close(context.Background())

	/**
	* initialize server
	* routing & handlers
	 */
	mux := http.NewServeMux()

	/*
	 * configure middlewares chain
	 */
	mw := middleware.NewMiddleware(cfg)
	handler := middleware.Chain(
		mux,
		mw.LoggingMiddleware,
	)

	/*
	 * router
	 */
	routers.Router(cfg, mux, validate, mw)
	/**
	 * initialize server
	 */
	server := http.Server{
		Addr:    ":" + cfg.EnvVar.Port,
		Handler: handler,
	}

	/*
	 * log server information
	 */
	log.Printf("Serving files from  on port: %s\n", cfg.EnvVar.Port)
	log.Fatal(server.ListenAndServe())
}
