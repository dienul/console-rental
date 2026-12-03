package middleware

import (
	"net/http"

	"game-console-rental/internal/response"

	"github.com/gin-gonic/gin"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {

		value, exists := c.Get(ContextRole)

		role, ok := value.(string)

		if !exists || !ok {
			response.Fail(
				c,
				http.StatusUnauthorized,
				"Authentication is required",
				"UNAUTHORIZED",
				nil,
			)
			c.Abort()
			return
		}

		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		response.Fail(
			c,
			http.StatusForbidden,
			"You do not have permission",
			"FORBIDDEN",
			nil,
		)

		c.Abort()
	}
}
