package handler

import (
	"errors"
	"net/http"

	"game-console-rental/internal/domain"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/response"
	"game-console-rental/internal/service"

	"github.com/gin-gonic/gin"
)

type RentalPlanHandler struct {
	rentalPlanService *service.RentalPlanService
}

func NewRentalPlanHandler(
	rentalPlanService *service.RentalPlanService,
) *RentalPlanHandler {

	return &RentalPlanHandler{
		rentalPlanService: rentalPlanService,
	}
}

func (h *RentalPlanHandler) CreateRentalPlan(c *gin.Context) {

	var req dto.CreateRentalPlanRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Validation failed",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	plan, err := h.rentalPlanService.CreateRentalPlan(
		c.Request.Context(),
		req.PlatformID,
		req.DurationDays,
		req.Price,
	)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPlatformNotFound):

			response.Fail(
				c,
				http.StatusNotFound,
				"Platform not found",
				"PLATFORM_NOT_FOUND",
				nil,
			)

		case errors.Is(err, domain.ErrRentalPlanAlreadyExists):

			response.Fail(
				c,
				http.StatusConflict,
				"Rental plan already exists",
				"RENTAL_PLAN_ALREADY_EXISTS",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidRentalPlanInput):

			response.Fail(
				c,
				http.StatusBadRequest,
				"Validation failed",
				"VALIDATION_ERROR",
				nil,
			)

		default:

			response.Fail(
				c,
				http.StatusInternalServerError,
				"Internal server error",
				"INTERNAL_SERVER_ERROR",
				nil,
			)
		}

		return
	}

	response.Success(
		c,
		http.StatusCreated,
		"Rental plan created successfully",
		toRentalPlanResponse(plan),
	)
}

func toRentalPlanResponse(
	plan *domain.RentalPlan,
) dto.RentalPlanResponse {

	return dto.RentalPlanResponse{
		ID: plan.ID,
		Platform: dto.ConsolePlatformResponse{
			ID:       plan.Platform.ID,
			Name:     plan.Platform.Name,
			Category: plan.Platform.Category,
		},
		Name:         plan.Name,
		DurationDays: plan.DurationDays,
		Price:        plan.Price,
		IsActive:     plan.IsActive,
		CreatedAt:    plan.CreatedAt,
		UpdatedAt:    plan.UpdatedAt,
	}
}
