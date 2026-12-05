package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestPassword(t *testing.T) {
	password := strings.Repeat("a", 72)
	hash, err := HashPassword(password)

	require.NoError(t, err)
	require.NotEqual(t, password, hash)
	require.True(t, ComparePassword(hash, password))
	require.False(t, ComparePassword(hash, "wrong"))
	require.False(t, ComparePassword("malformed", password))

	_, err = HashPassword(password + "a")
	require.Error(t, err)
}
func TestJWT(t *testing.T) {
	manager := NewJWTManager("test-key", 1)
	token, err := manager.GenerateToken(7, "customer")

	require.NoError(t, err)
	claims, err := manager.VerifyToken(token)

	require.NoError(t, err)
	require.Equal(t, "7", claims.Subject)
	require.Equal(t, "customer", claims.Role)
	require.EqualValues(t, 3600, manager.ExpiresIn())

	for _, tt := range []struct {
		name   string
		method jwt.SigningMethod
		exp    *jwt.NumericDate
		key    string
		want   error
	}{
		{
			"expired",
			jwt.SigningMethodHS256,
			jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			"test-key",
			ErrExpiredToken,
		},
		{
			"missing_expiration",
			jwt.SigningMethodHS256,
			nil,
			"test-key",
			ErrInvalidToken,
		},
		{"wrong_algorithm",
			jwt.SigningMethodHS512,
			claims.ExpiresAt,
			"test-key",
			ErrInvalidToken,
		},
		{
			"wrong_signature",
			jwt.SigningMethodHS256,
			claims.ExpiresAt,
			"wrong",
			ErrInvalidToken,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			token, err := jwt.NewWithClaims(tt.method, jwt.RegisteredClaims{ExpiresAt: tt.exp}).SignedString([]byte(tt.key))
			require.NoError(t, err)

			_, err = manager.VerifyToken(token)
			require.ErrorIs(t, err, tt.want)
		})
	}
}
