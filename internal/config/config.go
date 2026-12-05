package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName string
	AppEnv  string
	Port    string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret          string
	JWTExpirationHours int

	RAWGBaseURL string
	RAWGAPIKey  string

	AdminName     string
	AdminEmail    string
	AdminPassword string
}

func LoadEnv() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load .env")
		}
	}

	jwtHours, err := strconv.Atoi(
		os.Getenv("JWT_EXPIRATION_HOURS"),
	)

	if err != nil || jwtHours <= 0 || int64(jwtHours) > int64((1<<63-1)/time.Hour) {
		return nil, fmt.Errorf("invalid JWT_EXPIRATION_HOURS")
	}

	cfg := &Config{
		AppName: os.Getenv("APP_NAME"),
		AppEnv:  os.Getenv("APP_ENV"),
		Port:    os.Getenv("PORT"),

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),

		JWTSecret:          os.Getenv("JWT_SECRET"),
		JWTExpirationHours: jwtHours,

		RAWGBaseURL: os.Getenv("RAWG_BASE_URL"),
		RAWGAPIKey:  os.Getenv("RAWG_API_KEY"),

		AdminName:     os.Getenv("ADMIN_NAME"),
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	required := map[string]string{
		"APP_NAME":       c.AppName,
		"APP_ENV":        c.AppEnv,
		"PORT":           c.Port,
		"DB_HOST":        c.DBHost,
		"DB_PORT":        c.DBPort,
		"DB_USER":        c.DBUser,
		"DB_PASSWORD":    c.DBPassword,
		"DB_NAME":        c.DBName,
		"DB_SSLMODE":     c.DBSSLMode,
		"JWT_SECRET":     c.JWTSecret,
		"RAWG_BASE_URL":  c.RAWGBaseURL,
		"RAWG_API_KEY":   c.RAWGAPIKey,
		"ADMIN_NAME":     c.AdminName,
		"ADMIN_EMAIL":    c.AdminEmail,
		"ADMIN_PASSWORD": c.AdminPassword,
	}

	for key, value := range required {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf(
				"environment variable %s is required", key,
			)
		}
	}

	return nil
}
