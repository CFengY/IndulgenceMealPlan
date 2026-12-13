package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPasswordRoundTrip(t *testing.T) {
	password := strings.Repeat("命名", 22) + " tail "
	first, err := HashPassword(password)
	require.NoError(t, err)
	second, err := HashPassword(password)
	require.NoError(t, err)
	require.NotEqual(t, first, second)
	require.LessOrEqual(t, len(first), 255)
	require.NoError(t, verifyPassword(first, password))
	require.NoError(t, verifyPassword(second, password))
	require.ErrorIs(t, verifyPassword(first, strings.TrimSpace(password)), errInvalidCredentials)
}

func TestPasswordWorkLimited(t *testing.T) {
	for range cap(passwordSlots) {
		passwordSlots <- struct{}{}
		defer func() { <-passwordSlots }()
	}
	result, err := HashPassword("work-limit-test")
	require.ErrorIs(t, err, ErrAuthUnavailable)
	require.Empty(t, result)
}
