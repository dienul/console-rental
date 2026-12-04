package router

import (
	"net/http"

	"game-console-rental/internal/handler"
	"game-console-rental/internal/response"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	platformHandler *handler.PlatformHandler,
	consoleHandler *handler.ConsoleHandler,
	rentalPlanHandler *handler.RentalPlanHandler,
	topupHandler *handler.TopupHandler,
	rentalHandler *handler.RentalHandler,
	authMiddleware gin.HandlerFunc,
	adminMiddleware gin.HandlerFunc,
	customerMiddleware gin.HandlerFunc,
) *gin.Engine {

	r := gin.Default()
	r.SetTrustedProxies(nil)

	r.GET("/health", func(c *gin.Context) {
		response.Success(
			c,
			http.StatusOK,
			"Application is running",
			gin.H{
				"status": "healthy",
			},
		)
	})

	api := r.Group("/api/v1")

	registerAuthRoutes(api, authHandler)

	registerUserRoutes(
		api,
		userHandler,
		authMiddleware,
	)

	registerPlatformRoutes(
		api,
		platformHandler,
		authMiddleware,
		adminMiddleware,
	)

	registerConsoleRoutes(
		api,
		consoleHandler,
		authMiddleware,
		adminMiddleware,
	)

	registerRentalPlanRoutes(
		api,
		rentalPlanHandler,
		authMiddleware,
		adminMiddleware,
	)

	registerTopupRoutes(
		api,
		topupHandler,
		authMiddleware,
		customerMiddleware,
		adminMiddleware,
	)

	registerRentalRoutes(
		api,
		rentalHandler,
		authMiddleware,
		customerMiddleware,
		adminMiddleware,
	)

	return r
}
