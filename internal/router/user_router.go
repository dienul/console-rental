package router

import (
	"game-console-rental/internal/handler"

	"github.com/gin-gonic/gin"
)

func registerUserRoutes(
	group *gin.RouterGroup,
	userHandler *handler.UserHandler,
	authMiddleware gin.HandlerFunc,
) {
	userGroup := group.Group("/users")

	userGroup.Use(authMiddleware)

	userGroup.GET("/me", userHandler.GetProfile)
}
