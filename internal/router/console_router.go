package router

import (
	"game-console-rental/internal/handler"

	"github.com/gin-gonic/gin"
)

func registerConsoleRoutes(
	group *gin.RouterGroup,
	consoleHandler *handler.ConsoleHandler,
	authMiddleware gin.HandlerFunc,
	adminMiddleware gin.HandlerFunc,
) {

	adminGroup := group.Group("/admin")

	adminGroup.Use(
		authMiddleware,
		adminMiddleware,
	)

	adminGroup.POST(
		"/consoles",
		consoleHandler.CreateConsole,
	)

	adminGroup.PUT(
		"/consoles/:id",
		consoleHandler.UpdateConsole,
	)
}
