package access

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestSharedDecisions(t *testing.T) {
	store := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: store.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	key := strings.Repeat("k", 32)
	first, err := New(client, key)
	require.NoError(t, err)
	second, err := New(client, key)
	require.NoError(t, err)
	ctx := context.Background()

	allowed, err := first.Allowed(ctx, "42", "session.read")
	require.NoError(t, err)
	require.True(t, allowed)
	allowed, err = second.Allowed(ctx, "42", "system.inspect")
	require.NoError(t, err)
	require.False(t, allowed)
	require.NoError(t, client.HSet(ctx, first.prefix+"roles", "42", "operator").Err())
	allowed, err = second.Allowed(ctx, "42", "system.inspect")
	require.NoError(t, err)
	require.True(t, allowed)

	require.NoError(t, first.Revoke(ctx, "token-id", time.Now().Add(time.Minute)))
	revoked, err := second.Revoked(ctx, "token-id")
	require.NoError(t, err)
	require.True(t, revoked)

	for i := 0; i < 121; i++ {
		ok, err := second.RequestAllowed(ctx, "127.0.0.1")
		require.NoError(t, err)
		require.Equal(t, i < 120, ok)
	}
	store.FastForward(2 * time.Minute)
	ok, err := first.RequestAllowed(ctx, "127.0.0.1")
	require.NoError(t, err)
	require.True(t, ok)
}
