package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	DatabaseURL        string
	JWTSecret          string
	JWTExpirationHours int
	ExpiryWarningDays  int
}

func Load() *Config {
	_ = godotenv.Load()

	jwtExp, err := strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "24"))

	if err != nil {
		log.Fatalf("JWT_EXPIRATION_HOURS inválido: %v", err)
	}

	expiryDays, err := strconv.Atoi(getEnv("EXPIRY_WARNING_DAYS", "7"))

	if err != nil {
		log.Fatalf("EXPIRY_WARNING_DAYS inválido: %v", err)
	}

	return &Config{
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", ""),
		JWTSecret:          getEnv("JWT_SECRET", ""),
		JWTExpirationHours: jwtExp,
		ExpiryWarningDays:  expiryDays,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return fallback
}
