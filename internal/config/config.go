package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	JWTSecret     string
	DatabaseURL   string
	SecureCookies bool
	RabbitMQUrl   string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		slog.Error("No .env file found, using system environment variables")
	}

	return &Config{
		Port:          os.Getenv("PORT"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		SecureCookies: os.Getenv("SECURE_COOKIES") == "true",
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		RabbitMQUrl:   os.Getenv("RABBITMQ_CONNECTION_URL"),
	}
}
