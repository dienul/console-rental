package middleware

import (
	"game-console-rental/internal/auth"
	"game-console-rental/internal/domain"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthenticationAndRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := auth.NewJWTManager("test-key", 1)
	token := func(m *auth.JWTManager, id int64, role string) string {
		value, err := m.GenerateToken(id, role)
		require.NoError(t, err)
		return "Bearer " + value
	}

	for _, tc := range []struct {
		name, header string
		status       int
		code         string
	}{
		{
			"missing",
			"",
			401,
			"UNAUTHORIZED",
		},
		{
			"scheme",
			"Basic abc",
			401,
			"INVALID_TOKEN",
		},
		{
			"bad_token",
			"Bearer broken",
			401,
			"INVALID_TOKEN",
		},
		{
			"expired",
			token(auth.NewJWTManager("test-key", -1), 7, domain.RoleCustomer),
			401, "TOKEN_EXPIRED",
		},
		{
			"unknown_role",
			token(manager, 7, "unknown"),
			401,
			"INVALID_TOKEN",
		},
		{
			"invalid_subject",
			token(manager, 0, domain.RoleCustomer),
			401,
			"INVALID_TOKEN",
		},
		{
			"wrong_role",
			token(manager, 7, domain.RoleAdmin),
			403,
			"FORBIDDEN",
		},
		{
			"customer",
			token(manager, 7, domain.RoleCustomer),
			204,
			"",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()

			engine.GET("/", Authenticate(manager), RequireRole(domain.RoleCustomer), func(c *gin.Context) {
				assert.Equal(t, int64(7), c.MustGet(ContextUserID))
				assert.Equal(t, domain.RoleCustomer, c.MustGet(ContextRole))
				c.Status(http.StatusNoContent)
			})

			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("Authorization", tc.header)
			rec := httptest.NewRecorder()

			engine.ServeHTTP(rec, req)

			assert.Equal(t, tc.status, rec.Code)
			if tc.code != "" {
				assert.Contains(t, rec.Body.String(), tc.code)
			}
		})
	}
}
