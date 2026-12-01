package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestPreviewIdentifiesPlatformTokensWithoutBlockingProjectJWTs(t *testing.T) {
	for _, kind := range []string{"access", "refresh", sandboxTerminalTicketType} {
		for _, expires := range []int64{time.Now().Add(time.Hour).Unix(), time.Now().Add(-time.Hour).Unix()} {
			claims := jwt.MapClaims{"user_id": "user", "tenant_id": 1, "type": kind, "exp": expires}
			platform, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(getJwtSecret()))
			require.NoError(t, err)
			require.True(t, IsPlatformUserToken(platform), "expired credentials must also be isolated")
			project, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("project-owned-signing-key"))
			require.NoError(t, err)
			require.False(t, IsPlatformUserToken(project), "claim names alone do not identify a platform token")
		}
	}
	for _, value := range []string{"", "opaque-project-token", "invalid.jwt.value"} {
		require.False(t, IsPlatformUserToken(value))
	}
}
