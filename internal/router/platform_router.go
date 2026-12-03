package router

import (
	"game-console-rental/internal/handler"

	"github.com/gin-gonic/gin"
)

func registerPlatformRoutes(
	group *gin.RouterGroup,
	platformHandler *handler.PlatformHandler,
	authMiddleware gin.HandlerFunc,
	adminMiddleware gin.HandlerFunc,
) {

	// Public routes
	platformGroup := group.Group("/platforms")

	platformGroup.GET(
		"",
		platformHandler.GetPlatforms,
	)

	platformGroup.GET(
		"/:id",
		platformHandler.GetPlatformDetail,
	)

	// Admin routes
	adminGroup := group.Group("/admin")

	adminGroup.Use(
		authMiddleware,
		adminMiddleware,
	)

	adminGroup.GET(
		"/rawg/platforms",
		platformHandler.ExplorePlatforms,
	)

	adminGroup.POST(
		"/platforms/import",
		platformHandler.ImportPlatform,
	)
}
