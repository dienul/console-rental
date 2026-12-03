package router

import (
	"net/http"

	"game-console-rental/internal/handler"
	"game-console-rental/internal/response"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	authHandler *handler.AuthHandler,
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

	return r
}
