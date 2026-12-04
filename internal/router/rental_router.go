package router

import (
	"game-console-rental/internal/handler"

	"github.com/gin-gonic/gin"
)

func registerRentalRoutes(
	group *gin.RouterGroup,
	rentalHandler *handler.RentalHandler,
	authMiddleware gin.HandlerFunc,
	customerMiddleware gin.HandlerFunc,
	adminMiddleware gin.HandlerFunc,
) {

	// Customer routes
	rentalGroup := group.Group("/rentals")

	rentalGroup.Use(
		authMiddleware,
		customerMiddleware,
	)

	rentalGroup.POST("", rentalHandler.CreateRental)
	rentalGroup.GET("", rentalHandler.GetCustomerRentals)
	rentalGroup.GET("/:id", rentalHandler.GetCustomerRentalDetail)

	// Admin routes
	adminGroup := group.Group("/admin/rentals")

	adminGroup.Use(
		authMiddleware,
		adminMiddleware,
	)

	adminGroup.GET("", rentalHandler.GetAdminRentals)
	adminGroup.GET("/:id", rentalHandler.GetAdminRentalDetail)
	adminGroup.PATCH("/:id/return", rentalHandler.ReturnRental)
}
