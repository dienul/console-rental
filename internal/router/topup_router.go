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
	adminMiddleware gin.HandlerFunc,
) {

	// Customer routes
	topupGroup := group.Group("/topups")

	topupGroup.Use(
		authMiddleware,
		customerMiddleware,
	)

	topupGroup.POST("", topupHandler.CreateTopup)
	topupGroup.GET("", topupHandler.GetCustomerTopups)
	topupGroup.GET("/:id", topupHandler.GetCustomerTopupDetail)

	// Admin routes
	adminGroup := group.Group("/admin/topups")

	adminGroup.Use(
		authMiddleware,
		adminMiddleware,
	)

	adminGroup.GET("", topupHandler.GetAdminTopups)
	adminGroup.GET("/:id", topupHandler.GetAdminTopupDetail)
	adminGroup.PATCH("/:id/approve", topupHandler.ApproveTopup)
	adminGroup.PATCH("/:id/reject", topupHandler.RejectTopup)
}
