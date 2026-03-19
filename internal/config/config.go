package config

import (
	"os"

	"github.com/joho/godotenv"
)

var Envs = initConfig()

type Config struct {
	Port               string
	DatabaseURL        string
	SendGridAPIKey    string
	SendGridFromEmail string
}

func initConfig() Config {
	// Load .env for local development; environment variables still take precedence.
	_ = godotenv.Load()

	return Config{
		Port:               getEnvOrPanic("PORT", "Port is required"),
		DatabaseURL:        getEnvOrPanic("DATABASE_URL", "Database URL is required"),
		SendGridAPIKey:    getEnvOrPanic("SENDGRID_API_KEY", "SendGrid API KEY is required"),
		SendGridFromEmail: getEnvOrPanic("SENDGRID_FROM_EMAIL", "SendGrid From email is required"),
	}
}

func getEnvOrPanic(key, err string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	panic(err)
}