package jwt

import "context"

// Revoker is the contract the JWT middleware uses to decide whether a
// token's session id has been logged out. Implementations live elsewhere
// (e.g. a Redis-backed denylist); pkg/jwt itself stays storage-free.
//
// IsRevoked must be fast — it runs on every authenticated request.
// Errors are treated as "not revoked" by callers (fail-open) so a
// transient Redis blip doesn't lock every user out. Document this
// trade-off where the revoker is constructed.
type Revoker interface {
	// IsRevoked reports whether the given session id has been added
	// to the denylist (typically via Revoke at logout).
	IsRevoked(ctx context.Context, sessionId int32) (bool, error)

	// Revoke records that sessionId should be rejected for at least
	// ttl. ttl should be the remaining lifetime of the token being
	// revoked, so the denylist self-prunes at token expiry — the
	// stored entry never outlives the token it represents.
	Revoke(ctx context.Context, sessionId int32, ttl int64) error
}

// NoopRevoker is a Revoker that never reports revocation and never
// errors. Useful in tests and as a safe default when no real revoker
// is configured.
type NoopRevoker struct{}

func (NoopRevoker) IsRevoked(context.Context, int32) (bool, error) { return false, nil }
func (NoopRevoker) Revoke(context.Context, int32, int64) error     { return nil }
