package grpc

import (
	"context"
	"path"

	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// getMethodName returns only the base method name from a full RPC path.
// e.g. "/package.Service/Method" → "Method".
func getMethodName(fullMethod string) string {
	return path.Base(fullMethod)
}

// getStatusCode maps a gRPC error to its canonical status code string.
func getStatusCode(err error) string {
	// Return "ok" for nil errors
	if err == nil {
		return "OK"
	}

	// Return "unknown" for non-gRPC errors
	st, ok := status.FromError(err)
	if !ok {
		return "unknown"
	}

	return st.Code().String()
}

// getOrigin looks for an "origin" header in the incoming metadata.
func getOrigin(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "unknown"
	}

	origins := md.Get("origin")
	if len(origins) == 0 {
		return "unknown"
	}
	return origins[0]
}
