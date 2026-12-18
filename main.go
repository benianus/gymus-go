package main

import (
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
	defer db.Close()

	/*
	 * configure middlewares
	 */

	mw := middleware.NewMiddleware(cfg)

	/**
	* initialize server
	* routing & handlers
	 */
	mux := http.NewServeMux()

	// Auth
	routers.Router(cfg, mux, validate, mw)
	/**
	 * initialize server
	 */
	server := http.Server{
		Addr:    ":" + cfg.EnvVar.Port,
		Handler: mux,
	}

	/*
	 * log server information
	 */
	log.Printf("Serving files from  on port: %s\n", cfg.EnvVar.Port)
	log.Fatal(server.ListenAndServe())
}
