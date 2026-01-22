package protoauth

import (
	"context"
	"fmt"
	"sync"

	pbprotoauth "github.com/paulheg/protoauth/gen/protoauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	registry = make(map[string]*pbprotoauth.RpcAuth)
	mu       sync.RWMutex
)

// RegisterMethodAuth registers auth metadata for a gRPC method
func RegisterMethodAuth(fullMethodName string, auth *pbprotoauth.RpcAuth) {
	mu.Lock()
	defer mu.Unlock()
	registry[fullMethodName] = auth
}

// GetMethodAuth retrieves auth metadata for a gRPC method
func GetMethodAuth(fullMethodName string) (*pbprotoauth.RpcAuth, bool) {
	mu.RLock()
	defer mu.RUnlock()
	auth, ok := registry[fullMethodName]
	return auth, ok
}

// AuthContext holds authentication information extracted from the request
type AuthContext struct {
	Authenticated bool
	Roles         []string
}

// AuthContextExtractor is a function that extracts authentication info from the gRPC context
type AuthContextExtractor func(ctx context.Context) (*AuthContext, error)

// UnaryServerInterceptor returns a gRPC unary server interceptor that enforces auth
func UnaryServerInterceptor(extractor AuthContextExtractor) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Get auth requirements for this method
		authReq, exists := GetMethodAuth(info.FullMethod)
		if !exists {
			// No auth requirements defined - deny by default
			return nil, status.Error(codes.PermissionDenied, "no auth policy defined for this method")
		}

		// Check if method is public
		if authReq.GetPublic() != nil {
			return handler(ctx, req)
		}

		// Method requires authentication
		authCtx, err := extractor(ctx)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, fmt.Sprintf("authentication failed: %v", err))
		}

		if !authCtx.Authenticated {
			return nil, status.Error(codes.Unauthenticated, "authentication required")
		}

		// Check authenticated requirements
		if authReq.GetAuthenticated() != nil {
			authReqs := authReq.GetAuthenticated()

			// Check roles (user must have at least one required role)
			if len(authReqs.Roles) > 0 {
				hasRole := false
				for _, requiredRole := range authReqs.Roles {
					for _, userRole := range authCtx.Roles {
						if userRole == requiredRole {
							hasRole = true
							break
						}
					}
					if hasRole {
						break
					}
				}
				if !hasRole {
					return nil, status.Error(codes.PermissionDenied, "insufficient roles")
				}
			}
		}

		return handler(ctx, req)
	}
}
