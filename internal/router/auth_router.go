package router

import (
	"game-console-rental/internal/handler"

	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(
	group *gin.RouterGroup,
	authHandler *handler.AuthHandler,
) {
	authGroup := group.Group("/auth")

	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)
}
