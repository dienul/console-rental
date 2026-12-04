package handler

import (
	"errors"
	"game-console-rental/internal/domain"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/response"
	"game-console-rental/internal/service"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type RentalHandler struct {
	rentalService *service.RentalService
}

func NewRentalHandler(
	rentalService *service.RentalService,
) *RentalHandler {

	return &RentalHandler{
		rentalService: rentalService,
	}
}

func (h *RentalHandler) CreateRental(c *gin.Context) {

	userID, ok := getRentalAuthenticatedUserID(c)

	if !ok {
		return
	}

	var req dto.CreateRentalRequest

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

	result, err := h.rentalService.CreateRental(
		c.Request.Context(),
		userID,
		req.ConsoleID,
		req.RentalPlanID,
	)

	if err != nil {
		handleRentalError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusCreated,
		"Rental created successfully",
		toCreateRentalResponse(result),
	)
}

func getRentalAuthenticatedUserID(
	c *gin.Context,
) (int64, bool) {

	value, exists := c.Get("user_id")

	if !exists {
		response.Fail(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			"UNAUTHORIZED",
			nil,
		)
		return 0, false
	}

	userID, ok := value.(int64)

	if !ok || userID <= 0 {
		response.Fail(
			c,
			http.StatusUnauthorized,
			"Invalid token",
			"INVALID_TOKEN",
			nil,
		)
		return 0, false
	}

	return userID, true
}

func (h *RentalHandler) GetCustomerRentals(
	c *gin.Context,
) {

	// 1. Get authenticated customer
	userID, ok := getRentalAuthenticatedUserID(c)

	if !ok {
		return
	}

	// 2. Bind query parameters
	var req dto.ListCustomerRentalRequest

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

	// 3. Capture current time
	now := time.Now().UTC()

	// 4. Execute service
	rentals, meta, err :=
		h.rentalService.GetCustomerRentals(
			c.Request.Context(),
			userID,
			req,
			now,
		)

	if err != nil {
		handleRentalError(c, err)
		return
	}

	// 5. Map rental responses
	results := make([]dto.RentalResponse, 0)

	for _, rental := range rentals {
		results = append(
			results,
			toRentalResponse(&rental, now),
		)
	}

	// 6. Return paginated response
	response.SuccessWithPagination(
		c,
		http.StatusOK,
		"Rental history retrieved successfully",
		results,
		&response.PaginationMeta{
			Page:       meta.Page,
			Limit:      meta.Limit,
			TotalItems: meta.TotalItems,
			TotalPages: meta.TotalPages,
		},
	)
}

func (h *RentalHandler) GetCustomerRentalDetail(
	c *gin.Context,
) {

	// 1. Get authenticated customer
	userID, ok := getRentalAuthenticatedUserID(c)

	if !ok {
		return
	}

	// 2. Parse rental ID
	rentalID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || rentalID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid rental ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 3. Retrieve owned rental
	rental, err :=
		h.rentalService.GetCustomerRentalDetail(
			c.Request.Context(),
			userID,
			rentalID,
		)

	if err != nil {
		handleRentalError(c, err)
		return
	}

	// 4. Return rental detail
	now := time.Now().UTC()

	response.Success(
		c,
		http.StatusOK,
		"Rental retrieved successfully",
		toRentalResponse(rental, now),
	)
}

func toAdminRentalResponse(
	rental *domain.Rental,
	now time.Time,
) dto.AdminRentalResponse {

	base := toRentalResponse(rental, now)

	return dto.AdminRentalResponse{
		RentalResponse: base,

		Console: dto.AdminRentalConsoleResponse{
			RentalConsoleResponse: base.Console,
			SerialNumber:          rental.Console.SerialNumber,
		},

		Customer: dto.RentalCustomerResponse{
			ID:    rental.User.ID,
			Name:  rental.User.Name,
			Email: rental.User.Email,
		},

		ReturnedBy: rental.ReturnedBy,
	}
}

func (h *RentalHandler) GetAdminRentals(
	c *gin.Context,
) {

	// 1. Bind query parameters
	var req dto.ListAdminRentalRequest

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

	// 2. Capture current time
	now := time.Now().UTC()

	// 3. Execute service
	rentals, meta, err :=
		h.rentalService.GetAdminRentals(
			c.Request.Context(),
			req,
			now,
		)

	if err != nil {
		handleRentalError(c, err)
		return
	}

	// 4. Map admin responses
	results := make([]dto.AdminRentalResponse, 0)

	for _, rental := range rentals {
		results = append(
			results,
			toAdminRentalResponse(&rental, now),
		)
	}

	// 5. Return paginated response
	response.SuccessWithPagination(
		c,
		http.StatusOK,
		"Rentals retrieved successfully",
		results,
		&response.PaginationMeta{
			Page:       meta.Page,
			Limit:      meta.Limit,
			TotalItems: meta.TotalItems,
			TotalPages: meta.TotalPages,
		},
	)
}

func (h *RentalHandler) GetAdminRentalDetail(
	c *gin.Context,
) {

	// 1. Parse rental ID
	rentalID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || rentalID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid rental ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 2. Execute service
	rental, err :=
		h.rentalService.GetAdminRentalDetail(
			c.Request.Context(),
			rentalID,
		)

	if err != nil {
		handleRentalError(c, err)
		return
	}

	// 3. Return response
	response.Success(
		c,
		http.StatusOK,
		"Rental retrieved successfully",
		toAdminRentalResponse(
			rental,
			time.Now().UTC(),
		),
	)
}

func (h *RentalHandler) ReturnRental(
	c *gin.Context,
) {

	// 1. Get authenticated admin ID
	adminID, ok := getRentalAuthenticatedUserID(c)

	if !ok {
		return
	}

	// 2. Parse rental ID
	rentalID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || rentalID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid rental ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 3. Execute return transaction
	result, err := h.rentalService.ReturnRental(
		c.Request.Context(),
		rentalID,
		adminID,
	)

	if err != nil {
		handleRentalError(c, err)
		return
	}

	// 4. Return response
	response.Success(
		c,
		http.StatusOK,
		"Rental returned successfully",
		toReturnRentalResponse(result),
	)
}

func handleRentalError(
	c *gin.Context,
	err error,
) {

	var balanceErr *domain.InsufficientBalanceError

	switch {

	case errors.As(err, &balanceErr):

		response.Fail(
			c,
			http.StatusConflict,
			"Insufficient balance",
			"INSUFFICIENT_BALANCE",
			map[string]any{
				"available_balance": balanceErr.AvailableBalance,
				"required_balance":  balanceErr.RequiredBalance,
				"shortfall": balanceErr.RequiredBalance -
					balanceErr.AvailableBalance,
			},
		)

	case errors.Is(err, domain.ErrInsufficientBalance):

		response.Fail(
			c,
			http.StatusConflict,
			"Insufficient balance",
			"INSUFFICIENT_BALANCE",
			nil,
		)

	case errors.Is(err, domain.ErrUserNotFound):

		response.Fail(
			c,
			http.StatusNotFound,
			"User not found",
			"USER_NOT_FOUND",
			nil,
		)

	case errors.Is(err, domain.ErrConsoleNotFound):

		response.Fail(
			c,
			http.StatusNotFound,
			"Console not found",
			"CONSOLE_NOT_FOUND",
			nil,
		)

	case errors.Is(err, domain.ErrRentalPlanNotFound):

		response.Fail(
			c,
			http.StatusNotFound,
			"Rental plan not found",
			"RENTAL_PLAN_NOT_FOUND",
			nil,
		)

	case errors.Is(err, domain.ErrConsoleNotAvailable):

		response.Fail(
			c,
			http.StatusConflict,
			"Console is not available",
			"CONSOLE_NOT_AVAILABLE",
			nil,
		)

	case errors.Is(err, domain.ErrRentalPlanInactive):

		response.Fail(
			c,
			http.StatusConflict,
			"Rental plan is inactive",
			"RENTAL_PLAN_INACTIVE",
			nil,
		)

	case errors.Is(err, domain.ErrRentalPlanMismatch):

		response.Fail(
			c,
			http.StatusBadRequest,
			"Rental plan does not match console platform",
			"RENTAL_PLAN_MISMATCH",
			nil,
		)

	case errors.Is(err, domain.ErrOverdueRentalExists):

		response.Fail(
			c,
			http.StatusConflict,
			"Customer has an overdue rental",
			"OVERDUE_RENTAL_EXISTS",
			nil,
		)

	case errors.Is(err, domain.ErrInvalidRentalInput):

		response.Fail(
			c,
			http.StatusBadRequest,
			"Validation failed",
			"VALIDATION_ERROR",
			nil,
		)

	case errors.Is(err, domain.ErrRentalNotFound):

		response.Fail(
			c,
			http.StatusNotFound,
			"Rental not found",
			"RENTAL_NOT_FOUND",
			nil,
		)

	case errors.Is(err, domain.ErrInvalidRentalStatus):

		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid rental status",
			"VALIDATION_ERROR",
			nil,
		)

	case errors.Is(err, domain.ErrInvalidPagination),
		errors.Is(err, domain.ErrInvalidOrder):

		response.Fail(
			c,
			http.StatusBadRequest,
			"Validation failed",
			"VALIDATION_ERROR",
			nil,
		)

	case errors.Is(err, domain.ErrRentalAlreadyReturned):

		response.Fail(
			c,
			http.StatusConflict,
			"Rental has already been returned",
			"RENTAL_ALREADY_RETURNED",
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

func toCreateRentalResponse(
	result *domain.CreateRentalResult,
) dto.CreateRentalResponse {

	rental := result.Rental

	return dto.CreateRentalResponse{
		ID: rental.ID,

		Console: dto.RentalConsoleResponse{
			ID: rental.ConsoleID,
			Platform: dto.ConsolePlatformResponse{
				ID:       rental.Console.Platform.ID,
				Name:     rental.Console.Platform.Name,
				Category: rental.Console.Platform.Category,
			},
		},

		RentalPlan: dto.RentalPlanSnapshotResponse{
			ID:           rental.RentalPlanID,
			Name:         rental.RentalPlan.Name,
			DurationDays: rental.DurationDays,
		},

		RentalCost:      rental.RentalCost,
		SecurityDeposit: rental.SecurityDeposit,

		TotalPayment: rental.RentalCost +
			rental.SecurityDeposit,

		RemainingBalance: result.RemainingBalance,
		Status:           rental.Status,
		RentedAt:         rental.RentedAt,
		DueDate:          rental.DueDate,
	}
}

func toRentalResponse(
	rental *domain.Rental,
	now time.Time,
) dto.RentalResponse {

	return dto.RentalResponse{
		ID: rental.ID,

		Console: dto.RentalConsoleResponse{
			ID: rental.ConsoleID,

			Platform: dto.ConsolePlatformResponse{
				ID:       rental.Console.Platform.ID,
				Name:     rental.Console.Platform.Name,
				Category: rental.Console.Platform.Category,
			},
		},

		RentalPlan: dto.RentalPlanSnapshotResponse{
			ID:           rental.RentalPlanID,
			Name:         rental.RentalPlan.Name,
			DurationDays: rental.DurationDays,
		},

		RentalCost:      rental.RentalCost,
		SecurityDeposit: rental.SecurityDeposit,

		TotalPayment: rental.RentalCost +
			rental.SecurityDeposit,

		Status:     rental.ComputedStatus(now),
		IsOverdue:  rental.IsOverdue(now),
		RentedAt:   rental.RentedAt,
		DueDate:    rental.DueDate,
		ReturnedAt: rental.ReturnedAt,
		CreatedAt:  rental.CreatedAt,
		UpdatedAt:  rental.UpdatedAt,
	}
}

func toReturnRentalResponse(
	result *domain.ReturnRentalResult,
) dto.ReturnRentalResponse {

	rental := result.Rental

	return dto.ReturnRentalResponse{
		ID:             rental.ID,
		ConsoleID:      rental.ConsoleID,
		UserID:         rental.UserID,
		Status:         rental.Status,
		RefundedAmount: result.RefundedAmount,
		ReturnedBy:     rental.ReturnedBy,
		ReturnedAt:     rental.ReturnedAt,
		Availability:   result.Availability,
	}
}
