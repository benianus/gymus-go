package config

import (
	"database/sql"
	"os"

	"github.com/benianus/gymus-go/internal/database"
	"github.com/joho/godotenv"
)

type ApiConfig struct {
	Db      *sql.DB
	Queries database.Queries
	EnvVar  EnvironemntVariables
	UserId  *int
}

type EnvironemntVariables struct {
	Port      string
	DbUrl     string
	Platform  string
	SecretKey string
	Issuer    string
	Audience  string
	UploadDir string
}

func (cfg *ApiConfig) LoadEnvVariables() error {
	if err := godotenv.Load("./.env"); err != nil {
		return err
	}

	port := os.Getenv("PORT")
	dbUrl := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	secretKey := os.Getenv("SECRET_KEY")
	issuer := os.Getenv("ISSUER")
	audience := os.Getenv("AUDIENCE")
	uploadDir := os.Getenv("UPLOAD_DIR")

	cfg.EnvVar.Port = port
	cfg.EnvVar.DbUrl = dbUrl
	cfg.EnvVar.SecretKey = secretKey
	cfg.EnvVar.Platform = platform
	cfg.EnvVar.Issuer = issuer
	cfg.EnvVar.Audience = audience
	cfg.EnvVar.UploadDir = uploadDir

	return nil
}

func (cfg *ApiConfig) LoadDatabase() (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.EnvVar.DbUrl)

	if err != nil {
		return nil, err
	}

	dbQueries := database.New(db)

	cfg.Db = db
	cfg.Queries = *dbQueries

	return db, nil
}
