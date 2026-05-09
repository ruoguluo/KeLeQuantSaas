package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignAndParseToken(t *testing.T) {
	svc := NewService("test-secret-key-that-is-32-chars!!", 24)

	token, err := svc.SignToken(42, "user")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := svc.ParseToken(token)
	require.NoError(t, err)

	assert.Equal(t, uint(42), claims.UserID)
	assert.Equal(t, "user", claims.Role)
}

func TestParseToken_InvalidToken(t *testing.T) {
	svc := NewService("test-secret-key-that-is-32-chars!!", 24)

	_, err := svc.ParseToken("invalid-token")
	assert.Error(t, err)
}

func TestParseToken_WrongSecret(t *testing.T) {
	svc1 := NewService("secret-key-one-at-least-32-chars!!", 24)
	svc2 := NewService("secret-key-two-at-least-32-chars!!", 24)

	token, err := svc1.SignToken(1, "user")
	require.NoError(t, err)

	_, err = svc2.ParseToken(token)
	assert.Error(t, err)
}
