package app

import (
	"game-console-rental/internal/auth"
	"game-console-rental/internal/config"
	"game-console-rental/internal/domain"
	"game-console-rental/internal/external/rawg"
	"game-console-rental/internal/handler"
	"game-console-rental/internal/middleware"
	"game-console-rental/internal/repository"
	"game-console-rental/internal/router"
	"game-console-rental/internal/seed"
	"game-console-rental/internal/service"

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

	// JWT Manager
	jwtManager := auth.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTExpirationHours,
	)

	// External Client
	rawgClient := rawg.NewClient(
		cfg.RAWGBaseURL,
		cfg.RAWGAPIKey,
	)

	// Authentication Middleware
	authMiddleware := middleware.Authenticate(jwtManager)
	adminMiddleware := middleware.RequireRole(domain.RoleAdmin)
	customerMiddleware := middleware.RequireRole(domain.RoleCustomer)

	// Repository
	userRepo := repository.NewUserRepository(db)
	platformRepo := repository.NewPlatformRepository(db)
	consoleRepo := repository.NewConsoleRepository(db)
	rentalPlanRepo := repository.NewRentalPlanRepository(db)
	topupRepo := repository.NewTopupRepository(db)
	rentalRepo := repository.NewRentalRepository(db)

	// Service
	authService := service.NewAuthService(
		userRepo,
		jwtManager,
	)
	userService := service.NewUserService(userRepo)
	platformService := service.NewPlatformService(
		platformRepo,
		rawgClient,
	)
	consoleService := service.NewConsoleService(
		consoleRepo,
		platformRepo,
	)
	rentalPlanService := service.NewRentalPlanService(
		rentalPlanRepo,
		platformRepo,
	)
	topupService := service.NewTopupService(
		topupRepo,
		userRepo,
	)
	rentalService := service.NewRentalService(rentalRepo)

	// Handler
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	platformHandler := handler.NewPlatformHandler(platformService)
	consoleHandler := handler.NewConsoleHandler(consoleService)
	rentalPlanHandler := handler.NewRentalPlanHandler(rentalPlanService)
	topupHandler := handler.NewTopupHandler(topupService)
	rentalHandler := handler.NewRentalHandler(rentalService)

	// Router
	r := router.NewRouter(
		authHandler,
		userHandler,
		platformHandler,
		consoleHandler,
		rentalPlanHandler,
		topupHandler,
		rentalHandler,
		authMiddleware,
		adminMiddleware,
		customerMiddleware,
	)

	return &App{
		Config: cfg,
		DB:     db,
		Router: r,
	}, nil
}
