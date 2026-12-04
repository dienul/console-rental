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
