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

// @Summary Register
// @Description Register a customer account.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Request body"
// @Success 201 {object} response.BaseResponse{data=dto.UserResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorResponse} "EMAIL_ALREADY_EXISTS"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/auth/register [post]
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

// @Summary Login
// @Description Authenticate with email and password and return a JWT.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Request body"
// @Success 200 {object} response.BaseResponse{data=dto.LoginResponse} "Success"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorResponse} "VALIDATION_ERROR"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorResponse} "INVALID_CREDENTIALS"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorResponse} "INTERNAL_SERVER_ERROR"
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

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

	user, token, expiresIn, err := h.authService.Login(
		c.Request.Context(),
		req.Email,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			response.Fail(
				c,
				http.StatusUnauthorized,
				"Invalid email or password",
				"INVALID_CREDENTIALS",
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

	result := dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
		User: dto.LoginUserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	}

	response.Success(
		c,
		http.StatusOK,
		"Login successful",
		result,
	)
}
