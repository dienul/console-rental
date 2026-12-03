package router

import (
	"net/http"

	"game-console-rental/internal/response"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.BaseResponse{
			Success: true,
			Message: "Application is running",
			Data: gin.H{
				"status": "healthy",
			},
			Error: nil,
		})
	})

	return r
}
