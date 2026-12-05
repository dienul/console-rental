package config

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDB(cfg *Config) (*gorm.DB, error) {
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   "/" + cfg.DBName,
	}

	query := dsn.Query()
	query.Set("sslmode", cfg.DBSSLMode)
	query.Set("TimeZone", "UTC")
	dsn.RawQuery = query.Encode()

	db, err := gorm.Open(
		postgres.Open(dsn.String()),
		&gorm.Config{
			DisableAutomaticPing: true,
			Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
				LogLevel:             logger.Warn,
				ParameterizedQueries: true,
			}),
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to initialize database")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to connect to PostgreSQL")
	}

	return db, nil
}
