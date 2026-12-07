package jwtx

import (
	"bytes"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestAcrossInstances(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	first, err := New(key, "test")
	require.NoError(t, err)
	second, err := New(key, "test")
	require.NoError(t, err)
	raw, err := first.Issue(42, "wechat", time.Hour)
	require.NoError(t, err)
	claims, err := second.Verify(raw)
	require.NoError(t, err)
	require.Equal(t, "42", claims.Subject)
	other, err := first.Issue(42, "wechat", time.Hour)
	require.NoError(t, err)
	require.NotEqual(t, raw, other)

	for _, tc := range []struct {
		name   string
		method jwt.SigningMethod
		issuer string
		expiry *jwt.NumericDate
	}{
		{"expired", jwt.SigningMethodHS256, "test", jwt.NewNumericDate(time.Now().Add(-time.Hour))},
		{"missing expiry", jwt.SigningMethodHS256, "test", nil},
		{"wrong issuer", jwt.SigningMethodHS256, "another", claims.ExpiresAt},
		{"wrong algorithm", jwt.SigningMethodHS384, "test", claims.ExpiresAt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := claims
			invalid.Issuer, invalid.ExpiresAt = tc.issuer, tc.expiry
			raw, err := jwt.NewWithClaims(tc.method, invalid).SignedString(key)
			require.NoError(t, err)
			_, err = second.Verify(raw)
			require.Error(t, err)
		})
	}
}
