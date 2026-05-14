package jwt

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisRevoker is a Revoker backed by Redis. Each revoked session id
// is stored as a key with TTL = remaining token lifetime, so the
// denylist self-prunes at the natural token-expiry moment and never
// grows unboundedly.
//
// Keys are namespaced to keep this revoker safely co-located with
// other Redis users; callers don't have to invent a non-colliding
// prefix.
type RedisRevoker struct {
	client *redis.Client
	prefix string // e.g. "jwt:revoked:" — never empty
}

const defaultRevokerPrefix = "jwt:revoked:"

// NewRedisRevoker wires a Redis client into a Revoker. The prefix is
// optional; default is "jwt:revoked:".
func NewRedisRevoker(client *redis.Client, prefix string) *RedisRevoker {
	if prefix == "" {
		prefix = defaultRevokerPrefix
	}
	return &RedisRevoker{client: client, prefix: prefix}
}

func (r *RedisRevoker) key(sessionId int32) string {
	return fmt.Sprintf("%s%d", r.prefix, sessionId)
}

// IsRevoked returns true when the session id has a denylist entry.
// Redis Nil (key absent) is the common case and not an error.
func (r *RedisRevoker) IsRevoked(ctx context.Context, sessionId int32) (bool, error) {
	_, err := r.client.Get(ctx, r.key(sessionId)).Result()
	if err == nil {
		return true, nil
	}
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	return false, err
}

// Revoke writes the denylist entry. ttl is the remaining lifetime of
// the token being revoked (seconds); we floor at 1s so a clock-skew
// token still gets at least a moment of denial. A non-positive ttl
// (already-expired token) is a no-op.
func (r *RedisRevoker) Revoke(ctx context.Context, sessionId int32, ttl int64) error {
	if ttl <= 0 {
		return nil
	}
	return r.client.Set(ctx, r.key(sessionId), "1", time.Duration(ttl)*time.Second).Err()
}
