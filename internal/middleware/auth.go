package middleware

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"game-console-rental/internal/auth"
	"game-console-rental/internal/domain"
	"game-console-rental/internal/response"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "role"
)

func Authenticate(
	jwtManager *auth.JWTManager,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		// 1. Get Authorization header
		header := c.GetHeader("Authorization")

		if header == "" {
			response.Fail(
				c,
				http.StatusUnauthorized,
				"Authorization header is required",
				"UNAUTHORIZED",
				nil,
			)
			c.Abort()
			return
		}

		// 2. Validate Bearer token format
		parts := strings.Fields(header)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			response.Fail(
				c,
				http.StatusUnauthorized,
				"Invalid authorization header",
				"INVALID_TOKEN",
				nil,
			)
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. Verify JWT
		claims, err := jwtManager.VerifyToken(tokenString)

		if err != nil {
			code := "INVALID_TOKEN"
			message := "Invalid access token"

			if errors.Is(err, auth.ErrExpiredToken) {
				code = "TOKEN_EXPIRED"
				message = "Access token has expired"
			}

			response.Fail(
				c,
				http.StatusUnauthorized,
				message,
				code,
				nil,
			)
			c.Abort()
			return
		}

		// 4. Convert subject into user ID
		userID, err := strconv.ParseInt(
			claims.Subject, 10, 64,
		)

		if err != nil || userID <= 0 {
			response.Fail(
				c,
				http.StatusUnauthorized,
				"Invalid token subject",
				"INVALID_TOKEN",
				nil,
			)
			c.Abort()
			return
		}

		// 5. Validate role claim
		if claims.Role != domain.RoleAdmin &&
			claims.Role != domain.RoleCustomer {

			response.Fail(
				c,
				http.StatusUnauthorized,
				"Invalid token role",
				"INVALID_TOKEN",
				nil,
			)
			c.Abort()
			return
		}

		// 6. Store identity in Gin Context
		c.Set(ContextUserID, userID)
		c.Set(ContextRole, claims.Role)

		// 7. Continue to next middleware or handler
		c.Next()
	}
}
