package handler

import (
	"errors"
	"net/http"
	"strings"

	"game-console-rental/internal/domain"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/response"
	"game-console-rental/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(
	authService *service.AuthService,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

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

	user, err := h.authService.Register(
		c.Request.Context(),
		strings.TrimSpace(req.Name),
		req.Email,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmailAlreadyExists):
			response.Fail(
				c,
				http.StatusConflict,
				"Email already registered",
				"EMAIL_ALREADY_EXISTS",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidUserInput):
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

	result := dto.UserResponse{
		ID:            user.ID,
		Name:          user.Name,
		Email:         user.Email,
		Role:          user.Role,
		DepositAmount: user.DepositAmount,
		CreatedAt:     user.CreatedAt,
	}

	response.Success(
		c,
		http.StatusCreated,
		"Registration successful",
		result,
	)
}
