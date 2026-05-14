package api

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	pkgRedis "github.com/dejavu-project/pkg/redis"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/sirupsen/logrus"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedArtemisServiceServer
	handler     *handlers.Handler
	jwtService  jwt.JwtService
	revoker     jwt.Revoker
	redisClient *pkgRedis.RedisClient
	appVersion  string
	logger      *logrus.Entry
}

// SkipJwtForPath returns true for HTTP paths that should not require JWT (public endpoints).
// Define public routes here so auth policy lives next to the API.
// /auth/logout deliberately stays auth-protected: the handler needs
// the caller's session id from the JWT to write the denylist entry.
func SkipJwtForPath(path string) bool {
	switch path {
	case "/api/v1/health":
		return true
	case "/api/v1/wishlists":
		return true
	case "/api/v1/newsletters":
		return true
	case "/api/v1/auth/register":
		return true
	case "/api/v1/auth/login":
		return true
	default:
		return false
	}
}

// NewServer creates a new handler. revoker may be nil — auth-protected
// routes are then served without the denylist check (the noop default).
func NewServer(handler *handlers.Handler, jwtService jwt.JwtService, revoker jwt.Revoker, redisClient *pkgRedis.RedisClient, appVersion string) *Server {
	if revoker == nil {
		revoker = jwt.NoopRevoker{}
	}
	return &Server{
		handler:     handler,
		jwtService:  jwtService,
		revoker:     revoker,
		redisClient: redisClient,
		appVersion:  appVersion,
		logger:      logrus.WithField("module", "server"),
	}
}

func (s *Server) cacheKey(parts ...string) string {
	return fmt.Sprintf("%s:%s", s.appVersion, strings.Join(parts, ":"))
}

// cacheGet gets a message from the cache.
func (s *Server) cacheGet(ctx context.Context, key string, dst proto.Message) bool {
	data, err := s.redisClient.Get(ctx, key).Bytes()
	if err != nil {
		if err != pkgRedis.Nil {
			s.logger.WithError(err).Error("cache get failed")
		}
		return false
	}
	if err := proto.Unmarshal(data, dst); err != nil {
		s.logger.WithError(err).Error("cache unmarshal failed")
		return false
	}
	return true
}

// cacheDelete deletes a message from the cache.
func (s *Server) cacheDelete(ctx context.Context, key string) {
	if err := s.redisClient.Del(ctx, key).Err(); err != nil {
		s.logger.WithError(err).Error("cache delete failed")
	}
}

// cacheSet sets a message in the cache.
func (s *Server) cacheSet(ctx context.Context, key string, msg proto.Message, ttl time.Duration) {
	data, err := proto.Marshal(msg)
	if err != nil {
		s.logger.WithError(err).Error("cache marshal failed")
		return
	}
	if err := s.redisClient.Set(ctx, key, data, ttl).Err(); err != nil {
		s.logger.WithError(err).Error("cache set failed")
	}
}

// Health returns an empty response to indicate the service is healthy.
func (s *Server) Health(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// userCacheKey is cacheKey but namespaced under a user id (appended at
// the end so the resource path stays the visible prefix when grepping
// keys in Redis). Two users never share a cached payload.
func (s *Server) userCacheKey(userId int32, parts ...string) string {
	all := make([]string, 0, len(parts)+2)
	all = append(all, parts...)
	all = append(all, "u", fmt.Sprintf("%d", userId))
	return s.cacheKey(all...)
}
