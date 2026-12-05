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

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(
	userService *service.UserService,
) *UserHandler {

	return &UserHandler{
		userService: userService,
	}
}

// @Summary Get Profile
// @Description Read the profile and balance of the authenticated account. Requires authentication.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.BaseResponse{data=dto.ProfileResponse} "Success"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "UNAUTHORIZED, INVALID_TOKEN, TOKEN_EXPIRED"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorResponse} "USER_NOT_FOUND"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/users/me [get]
func (h *UserHandler) GetProfile(c *gin.Context) {

	// Get user ID from middleware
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

	// Get profile from service
	user, err := h.userService.GetProfile(
		c.Request.Context(),
		userID,
	)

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

	// Map domain to DTO
	result := dto.ProfileResponse{
		ID:            user.ID,
		Name:          user.Name,
		Email:         user.Email,
		Role:          user.Role,
		DepositAmount: user.DepositAmount,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}

	response.Success(
		c,
		http.StatusOK,
		"Profile retrieved successfully",
		result,
	)
}
