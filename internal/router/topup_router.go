package router

import (
	"game-console-rental/internal/handler"

	"github.com/gin-gonic/gin"
)

func registerTopupRoutes(
	group *gin.RouterGroup,
	topupHandler *handler.TopupHandler,
	authMiddleware gin.HandlerFunc,
	customerMiddleware gin.HandlerFunc,
) {

	topupGroup := group.Group("/topups")

	topupGroup.Use(
		authMiddleware,
		customerMiddleware,
	)

	topupGroup.POST(
		"",
		topupHandler.CreateTopup,
	)

	topupGroup.GET(
		"",
		topupHandler.GetCustomerTopups,
	)

	topupGroup.GET(
		"/:id",
		topupHandler.GetCustomerTopupDetail,
	)
}
