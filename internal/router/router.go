package router

import (
	"net/http"

	_ "game-console-rental/docs"

	"game-console-rental/internal/handler"
	"game-console-rental/internal/response"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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

	r.GET("/health", health)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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

type healthPayload struct {
	Status string `json:"status" example:"healthy"`
}

// @Summary Check health
// @Description Report application health.
// @Tags System
// @Produce json
// @Success 200 {object} response.BaseResponse{data=healthPayload} "Success"
// @Router /health [get]
func health(c *gin.Context) {
	response.Success(c, http.StatusOK, "Application is running", healthPayload{Status: "healthy"})
}
