package app

import (
	"game-console-rental/internal/config"
	"game-console-rental/internal/router"
	"game-console-rental/internal/seed"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type App struct {
	Config *config.Config
	DB     *gorm.DB
	Router *gin.Engine
}

func NewApp() (*App, error) {
	cfg, err := config.LoadEnv()
	if err != nil {
		return nil, err
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		return nil, err
	}

	// Database migration
	if err := config.MigrateDB(db); err != nil {
		if sqlDB, closeErr := db.DB(); closeErr == nil {
			sqlDB.Close()
		}
		return nil, err
	}

	// Admin seeder
	if err := seed.SeedAdmin(db, cfg); err != nil {
		if sqlDB, closeErr := db.DB(); closeErr == nil {
			sqlDB.Close()
		}
		return nil, err
	}

	r := router.NewRouter()

	return &App{
		Config: cfg,
		DB:     db,
		Router: r,
	}, nil
}
