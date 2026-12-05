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

type TopupHandler struct {
	topupService *service.TopupService
}

func NewTopupHandler(
	topupService *service.TopupService,
) *TopupHandler {

	return &TopupHandler{
		topupService: topupService,
	}
}

// @Summary Create Topup
// @Description Submit a transfer for manual verification. Balance increases after admin approval. Requires the customer role.
// @Tags Top ups
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateTopupRequest true "Request body"
// @Success 201 {object} response.BaseResponse{data=dto.TopupResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "USER_NOT_FOUND"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/topups [post]
func (h *TopupHandler) CreateTopup(c *gin.Context) {

	// 1. Get authenticated user ID
	value, exists := c.Get("user_id")

	if !exists {
		response.Fail(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			"UNAUTHORIZED",
			nil,
		)
		return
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
		return
	}

	// 2. Bind request body
	var req dto.CreateTopupRequest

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
	topup, err := h.topupService.CreateTopup(
		c.Request.Context(),
		userID,
		req.Amount,
		req.SenderName,
		req.BankName,
		req.TransferReference,
	)

	// 4. Handle error
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserNotFound):

			response.Fail(
				c,
				http.StatusNotFound,
				"User not found",
				"USER_NOT_FOUND",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidTopupInput):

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

	// 5. Return response
	response.Success(
		c,
		http.StatusCreated,
		"Top up submitted successfully",
		toTopupResponse(topup),
	)
}

// @Summary Get Customer Topups
// @Description List top ups submitted by the authenticated customer. Requires the customer role.
// @Tags Top ups
// @Produce json
// @Security BearerAuth
// @Param status query string false "status" Enums(pending,approved,rejected)
// @Param page query int false "page" default(1) minimum(1)
// @Param limit query int false "limit" default(10) minimum(1) maximum(100)
// @Param order query string false "order" default(desc) Enums(asc,desc)
// @Success 200 {object} response.BaseResponse{data=[]dto.TopupResponse,meta=response.PaginationMeta} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/topups [get]
func (h *TopupHandler) GetCustomerTopups(
	c *gin.Context,
) {

	// 1. Get authenticated user
	userID, ok := getTopupAuthenticatedUserID(c)

	if !ok {
		return
	}

	// 2. Bind query parameters
	var req dto.ListCustomerTopupRequest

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

	// 3. Execute service
	topups, meta, err :=
		h.topupService.GetCustomerTopups(
			c.Request.Context(),
			userID,
			req,
		)

	if err != nil {
		handleTopupReadError(c, err)
		return
	}

	// 4. Map response
	results := make([]dto.TopupResponse, 0)

	for _, topup := range topups {
		results = append(
			results,
			toTopupResponse(&topup),
		)
	}

	// 5. Return paginated response
	response.SuccessWithPagination(
		c,
		http.StatusOK,
		"Top up history retrieved successfully",
		results,
		&response.PaginationMeta{
			Page:       meta.Page,
			Limit:      meta.Limit,
			TotalItems: meta.TotalItems,
			TotalPages: meta.TotalPages,
		},
	)
}

// @Summary Get Customer Topup Detail
// @Description Read a top up belonging to the authenticated customer. Requires the customer role.
// @Tags Top ups
// @Produce json
// @Security BearerAuth
// @Param id path int true "Resource ID" minimum(1)
// @Success 200 {object} response.BaseResponse{data=dto.TopupResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "TOPUP_NOT_FOUND"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/topups/{id} [get]
func (h *TopupHandler) GetCustomerTopupDetail(
	c *gin.Context,
) {

	// 1. Get authenticated user
	userID, ok := getTopupAuthenticatedUserID(c)

	if !ok {
		return
	}

	// 2. Parse topup ID
	topupID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || topupID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid top up ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 3. Execute service
	topup, err :=
		h.topupService.GetCustomerTopupDetail(
			c.Request.Context(),
			userID,
			topupID,
		)

	if err != nil {
		handleTopupReadError(c, err)
		return
	}

	// 4. Return response
	response.Success(
		c,
		http.StatusOK,
		"Top up retrieved successfully",
		toTopupResponse(topup),
	)
}

func getTopupAuthenticatedUserID(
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

// @Summary Get Admin Topups
// @Description List top ups with customer data and optional search and status filters. Requires the admin role.
// @Tags Top ups
// @Produce json
// @Security BearerAuth
// @Param search query string false "search"
// @Param status query string false "status" Enums(pending,approved,rejected)
// @Param page query int false "page" default(1) minimum(1)
// @Param limit query int false "limit" default(10) minimum(1) maximum(100)
// @Param order query string false "order" default(desc) Enums(asc,desc)
// @Success 200 {object} response.BaseResponse{data=[]dto.AdminTopupResponse,meta=response.PaginationMeta} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/admin/topups [get]
func (h *TopupHandler) GetAdminTopups(
	c *gin.Context,
) {

	// 1. Bind query parameters
	var req dto.ListAdminTopupRequest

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

	// 2. Execute service
	topups, meta, err :=
		h.topupService.GetAdminTopups(
			c.Request.Context(),
			req,
		)

	if err != nil {
		handleTopupReadError(c, err)
		return
	}

	// 3. Map admin response
	results := make([]dto.AdminTopupResponse, 0)

	for _, topup := range topups {
		results = append(
			results,
			toAdminTopupResponse(&topup),
		)
	}

	// 4. Return paginated response
	response.SuccessWithPagination(
		c,
		http.StatusOK,
		"Top ups retrieved successfully",
		results,
		&response.PaginationMeta{
			Page:       meta.Page,
			Limit:      meta.Limit,
			TotalItems: meta.TotalItems,
			TotalPages: meta.TotalPages,
		},
	)
}

// @Summary Get Admin Topup Detail
// @Description Read a top up with customer information. Requires the admin role.
// @Tags Top ups
// @Produce json
// @Security BearerAuth
// @Param id path int true "Resource ID" minimum(1)
// @Success 200 {object} response.BaseResponse{data=dto.AdminTopupResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "TOPUP_NOT_FOUND"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/admin/topups/{id} [get]
func (h *TopupHandler) GetAdminTopupDetail(
	c *gin.Context,
) {

	// 1. Parse topup ID
	topupID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || topupID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid top up ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 2. Execute service
	topup, err :=
		h.topupService.GetAdminTopupDetail(
			c.Request.Context(),
			topupID,
		)

	if err != nil {
		handleTopupReadError(c, err)
		return
	}

	// 3. Return response
	response.Success(
		c,
		http.StatusOK,
		"Top up retrieved successfully",
		toAdminTopupResponse(topup),
	)
}

func handleTopupVerificationError(
	c *gin.Context,
	err error,
) {

	switch {
	case errors.Is(err, domain.ErrTopupAlreadyProcessed):

		response.Fail(
			c,
			http.StatusConflict,
			"Top up has already been processed",
			"TOPUP_ALREADY_PROCESSED",
			nil,
		)

	case errors.Is(err, domain.ErrTransferAlreadyCredited):

		response.Fail(
			c,
			http.StatusConflict,
			"Transfer has already been credited",
			"TRANSFER_ALREADY_CREDITED",
			nil,
		)

	default:

		handleTopupReadError(c, err)
	}
}

// @Summary Approve Topup
// @Description Approve a pending transfer and credit its amount once. Requires the admin role.
// @Tags Top ups
// @Produce json
// @Security BearerAuth
// @Param id path int true "Resource ID" minimum(1)
// @Success 200 {object} response.BaseResponse{data=dto.AdminTopupResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "TOPUP_NOT_FOUND"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorResponse} "TOPUP_ALREADY_PROCESSED, TRANSFER_ALREADY_CREDITED"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/admin/topups/{id}/approve [patch]
func (h *TopupHandler) ApproveTopup(
	c *gin.Context,
) {

	// 1. Get authenticated admin ID
	adminID, ok := getTopupAuthenticatedUserID(c)

	if !ok {
		return
	}

	// 2. Parse topup ID
	topupID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || topupID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid top up ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 3. Execute approval
	topup, err := h.topupService.ApproveTopup(
		c.Request.Context(),
		topupID,
		adminID,
	)

	if err != nil {
		handleTopupVerificationError(c, err)
		return
	}

	// 4. Return response
	response.Success(
		c,
		http.StatusOK,
		"Top up approved successfully",
		toAdminTopupResponse(topup),
	)
}

// @Summary Reject Topup
// @Description Reject a pending transfer with a reason. The balance is unchanged. Requires the admin role.
// @Tags Top ups
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Resource ID" minimum(1)
// @Param request body dto.RejectTopupRequest true "Request body"
// @Success 200 {object} response.BaseResponse{data=dto.AdminTopupResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorResponse} "FORBIDDEN"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "TOPUP_NOT_FOUND"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorResponse} "TOPUP_ALREADY_PROCESSED"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/admin/topups/{id}/reject [patch]
func (h *TopupHandler) RejectTopup(
	c *gin.Context,
) {

	// 1. Get authenticated admin ID
	adminID, ok := getTopupAuthenticatedUserID(c)

	if !ok {
		return
	}

	// 2. Parse topup ID
	topupID, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil || topupID <= 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid top up ID",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	// 3. Bind request body
	var req dto.RejectTopupRequest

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

	// 4. Execute rejection
	topup, err := h.topupService.RejectTopup(
		c.Request.Context(),
		topupID,
		adminID,
		req.RejectionReason,
	)

	if err != nil {
		handleTopupVerificationError(c, err)
		return
	}

	// 5. Return response
	response.Success(
		c,
		http.StatusOK,
		"Top up rejected successfully",
		toAdminTopupResponse(topup),
	)
}

func handleTopupReadError(
	c *gin.Context,
	err error,
) {

	switch {
	case errors.Is(err, domain.ErrTopupNotFound):

		response.Fail(
			c,
			http.StatusNotFound,
			"Top up not found",
			"TOPUP_NOT_FOUND",
			nil,
		)

	case errors.Is(err, domain.ErrInvalidTopupStatus):

		response.Fail(
			c,
			http.StatusBadRequest,
			"Invalid top up status",
			"VALIDATION_ERROR",
			nil,
		)

	case errors.Is(err, domain.ErrInvalidTopupInput),
		errors.Is(err, domain.ErrInvalidPagination),
		errors.Is(err, domain.ErrInvalidOrder):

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

func toTopupResponse(
	topup *domain.Topup,
) dto.TopupResponse {

	return dto.TopupResponse{
		ID:                topup.ID,
		Amount:            topup.Amount,
		SenderName:        topup.SenderName,
		BankName:          topup.BankName,
		TransferReference: topup.TransferReference,
		Status:            topup.Status,
		RejectionReason:   topup.RejectionReason,
		VerifiedBy:        topup.VerifiedBy,
		VerifiedAt:        topup.VerifiedAt,
		CreatedAt:         topup.CreatedAt,
		UpdatedAt:         topup.UpdatedAt,
	}
}

func toAdminTopupResponse(
	topup *domain.Topup,
) dto.AdminTopupResponse {

	return dto.AdminTopupResponse{
		TopupResponse: toTopupResponse(topup),
		Customer: dto.TopupCustomerResponse{
			ID:    topup.User.ID,
			Name:  topup.User.Name,
			Email: topup.User.Email,
		},
	}
}
