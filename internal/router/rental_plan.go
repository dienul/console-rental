package router

import (
	"game-console-rental/internal/handler"

	"github.com/gin-gonic/gin"
)

func registerRentalPlanRoutes(
	group *gin.RouterGroup,
	rentalPlanHandler *handler.RentalPlanHandler,
	authMiddleware gin.HandlerFunc,
	adminMiddleware gin.HandlerFunc,
) {

	// Public routes
	group.GET(
		"/platforms/:id/plans",
		rentalPlanHandler.GetActiveRentalPlans,
	)

	// Admin routes
	adminGroup := group.Group("/admin")

	adminGroup.Use(
		authMiddleware,
		adminMiddleware,
	)

	adminGroup.POST(
		"/rental-plans",
		rentalPlanHandler.CreateRentalPlan,
	)

	adminGroup.PUT(
		"/rental-plans/:id",
		rentalPlanHandler.UpdateRentalPlanPrice,
	)

	adminGroup.PATCH(
		"/rental-plans/:id/status",
		rentalPlanHandler.UpdateRentalPlanStatus,
	)
}
