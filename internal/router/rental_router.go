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
) {

	rentalGroup := group.Group("/rentals")

	rentalGroup.Use(
		authMiddleware,
		customerMiddleware,
	)

	rentalGroup.POST(
		"",
		rentalHandler.CreateRental,
	)

	rentalGroup.GET(
		"",
		rentalHandler.GetCustomerRentals,
	)

	rentalGroup.GET(
		"/:id",
		rentalHandler.GetCustomerRentalDetail,
	)
}
