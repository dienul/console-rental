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

type ConsoleHandler struct {
	consoleService *service.ConsoleService
}

func NewConsoleHandler(
	consoleService *service.ConsoleService,
) *ConsoleHandler {

	return &ConsoleHandler{
		consoleService: consoleService,
	}
}

func (h *ConsoleHandler) CreateConsole(c *gin.Context) {

	var req dto.CreateConsoleRequest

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

	console, err := h.consoleService.CreateConsole(
		c.Request.Context(),
		req.PlatformID,
		req.SerialNumber,
		req.SecurityDeposit,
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

		case errors.Is(err, domain.ErrSerialNumberAlreadyExists):

			response.Fail(
				c,
				http.StatusConflict,
				"Serial number already exists",
				"SERIAL_NUMBER_ALREADY_EXISTS",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidConsoleInput):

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

	result := toAdminConsoleResponse(console)

	response.Success(
		c,
		http.StatusCreated,
		"Console created successfully",
		result,
	)
}

func (h *ConsoleHandler) UpdateConsole(c *gin.Context) {

	// 1. Parse path parameter
	id, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || id <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid console ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 2. Bind request body
	var req dto.UpdateConsoleRequest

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

	// 3. Execute service
	console, err := h.consoleService.UpdateConsole(
		c.Request.Context(),
		id,
		req.SerialNumber,
		req.SecurityDeposit,
	)

	// 4. Handle error
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrConsoleNotFound):

			response.Fail(
				c,
				http.StatusNotFound,
				"Console not found",
				"CONSOLE_NOT_FOUND",
				nil,
			)

		case errors.Is(err, domain.ErrConsoleCurrentlyRented):

			response.Fail(
				c,
				http.StatusConflict,
				"Console is currently rented",
				"CONSOLE_CURRENTLY_RENTED",
				nil,
			)

		case errors.Is(err, domain.ErrSerialNumberAlreadyExists):

			response.Fail(
				c,
				http.StatusConflict,
				"Serial number already exists",
				"SERIAL_NUMBER_ALREADY_EXISTS",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidConsoleInput):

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

	// 5. Return updated console
	response.Success(
		c,
		http.StatusOK,
		"Console updated successfully",
		toAdminConsoleResponse(console),
	)
}

func (h *ConsoleHandler) GetConsoles(c *gin.Context) {

	var req dto.ListConsoleRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Validation failed",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	consoles, meta, err :=
		h.consoleService.GetConsoles(
			c.Request.Context(),
			req,
		)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCategory):

			response.Fail(
				c,
				http.StatusBadRequest,
				"Unsupported platform category",
				"INVALID_CATEGORY",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidPagination),
			errors.Is(err, domain.ErrInvalidSort),
			errors.Is(err, domain.ErrInvalidOrder),
			errors.Is(err, domain.ErrInvalidConsoleInput):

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

	results := make([]dto.ConsoleResponse, 0)

	for _, console := range consoles {
		results = append(
			results,
			toConsoleResponse(&console),
		)
	}

	response.SuccessWithPagination(
		c,
		http.StatusOK,
		"Consoles retrieved successfully",
		results,
		&response.PaginationMeta{
			Page:       meta.Page,
			Limit:      meta.Limit,
			TotalItems: meta.TotalItems,
			TotalPages: meta.TotalPages,
		},
	)
}

func (h *ConsoleHandler) GetConsoleDetail(c *gin.Context) {

	id, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || id <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid console ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	console, err :=
		h.consoleService.GetConsoleDetail(
			c.Request.Context(),
			id,
		)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrConsoleNotFound):

			response.Fail(
				c,
				http.StatusNotFound,
				"Console not found",
				"CONSOLE_NOT_FOUND",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidConsoleInput):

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

	// Map rental plans
	plans := make([]dto.ConsoleRentalPlanResponse, 0)

	for _, plan := range console.RentalPlans {
		plans = append(
			plans,
			dto.ConsoleRentalPlanResponse{
				ID:           plan.ID,
				Name:         plan.Name,
				DurationDays: plan.DurationDays,
				Price:        plan.Price,
				IsActive:     plan.IsActive,
			},
		)
	}

	// Map console detail
	result := dto.ConsoleDetailResponse{
		ConsoleResponse: toConsoleResponse(
			&console.Console,
		),
		RentalPlans: plans,
	}

	response.Success(
		c,
		http.StatusOK,
		"Console retrieved successfully",
		result,
	)
}

func toAdminConsoleResponse(
	console *domain.Console,
) dto.AdminConsoleResponse {

	return dto.AdminConsoleResponse{
		ID: console.ID,
		Platform: dto.ConsolePlatformResponse{
			ID:       console.Platform.ID,
			Name:     console.Platform.Name,
			Category: console.Platform.Category,
		},
		SerialNumber:    console.SerialNumber,
		Availability:    console.Availability,
		SecurityDeposit: console.SecurityDeposit,
		CreatedAt:       console.CreatedAt,
		UpdatedAt:       console.UpdatedAt,
	}
}

func toConsoleResponse(
	console *domain.Console,
) dto.ConsoleResponse {

	return dto.ConsoleResponse{
		ID: console.ID,
		Platform: dto.ConsolePlatformResponse{
			ID:       console.Platform.ID,
			Name:     console.Platform.Name,
			Category: console.Platform.Category,
		},
		Availability:    console.Availability,
		SecurityDeposit: console.SecurityDeposit,
	}
}
