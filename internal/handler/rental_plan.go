package handler

import (
	"errors"
	"net/http"
	"strconv"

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

// @Summary Create Rental Plan
// @Description Create one plan per platform and duration. Supported durations are 7, 30 and 365 days. Requires the admin role.
// @Tags Rental plans
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateRentalPlanRequest true "Request body"
// @Success 201 {object} response.BaseResponse{data=dto.RentalPlanResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "PLATFORM_NOT_FOUND"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorResponse} "RENTAL_PLAN_ALREADY_EXISTS"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/admin/rental-plans [post]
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

func handleRentalPlanUpdateError(
	c *gin.Context,
	err error,
) {

	switch {
	case errors.Is(err, domain.ErrRentalPlanNotFound):

		response.Fail(
			c,
			http.StatusNotFound,
			"Rental plan not found",
			"RENTAL_PLAN_NOT_FOUND",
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
}

// @Summary Update Rental Plan Price
// @Description Change the price for future rentals. Existing rental snapshots retain their prices. Requires the admin role.
// @Tags Rental plans
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Resource ID" minimum(1)
// @Param request body dto.UpdateRentalPlanPriceRequest true "Request body"
// @Success 200 {object} response.BaseResponse{data=dto.RentalPlanResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "RENTAL_PLAN_NOT_FOUND"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/admin/rental-plans/{id} [put]
func (h *RentalPlanHandler) UpdateRentalPlanPrice(
	c *gin.Context,
) {

	id, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || id <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid rental plan ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	var req dto.UpdateRentalPlanPriceRequest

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

	plan, err :=
		h.rentalPlanService.UpdateRentalPlanPrice(
			c.Request.Context(),
			id,
			req.Price,
		)

	if err != nil {
		handleRentalPlanUpdateError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Rental plan price updated successfully",
		toRentalPlanResponse(plan),
	)
}

// @Summary Update Rental Plan Status
// @Description Enable or disable the plan for future rentals. Requires the admin role.
// @Tags Rental plans
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Resource ID" minimum(1)
// @Param request body dto.UpdateRentalPlanStatusRequest true "Request body"
// @Success 200 {object} response.BaseResponse{data=dto.RentalPlanResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "RENTAL_PLAN_NOT_FOUND"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/admin/rental-plans/{id}/status [patch]
func (h *RentalPlanHandler) UpdateRentalPlanStatus(
	c *gin.Context,
) {

	id, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || id <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid rental plan ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	var req dto.UpdateRentalPlanStatusRequest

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

	plan, err :=
		h.rentalPlanService.UpdateRentalPlanStatus(
			c.Request.Context(),
			id,
			*req.IsActive,
		)

	if err != nil {
		handleRentalPlanUpdateError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Rental plan status updated successfully",
		toRentalPlanResponse(plan),
	)
}

// @Summary Get Active Rental Plans
// @Description List active rental plans for the platform.
// @Tags Rental plans
// @Produce json
// @Param id path int true "Resource ID" minimum(1)
// @Success 200 {object} response.BaseResponse{data=[]dto.ConsoleRentalPlanResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "PLATFORM_NOT_FOUND"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/platforms/{id}/plans [get]
func (h *RentalPlanHandler) GetActiveRentalPlans(
	c *gin.Context,
) {

	// 1. Parse platform ID
	platformID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || platformID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid platform ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 2. Execute service
	plans, err :=
		h.rentalPlanService.GetActiveRentalPlans(
			c.Request.Context(),
			platformID,
		)

	// 3. Handle error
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

	// 4. Map domain to public DTO
	results := make(
		[]dto.ConsoleRentalPlanResponse,
		0,
	)

	for _, plan := range plans {
		results = append(
			results,
			dto.ConsoleRentalPlanResponse{
				ID:           plan.ID,
				Name:         plan.Name,
				DurationDays: plan.DurationDays,
				Price:        plan.Price,
				IsActive:     plan.IsActive,
			},
		)
	}

	// 5. Return response
	response.Success(
		c,
		http.StatusOK,
		"Rental plans retrieved successfully",
		results,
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
