package auth

import "context"

type contextKey string

const userContextKey contextKey = "authUser"

// ContextUser represents the authenticated user attached to the request context.
type ContextUser struct {
	ID              string
	Role            string
	Status          string
	RejectionReason string
}

// WithUser attaches an authenticated user to the context.
func WithUser(ctx context.Context, user ContextUser) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// UserFromContext retrieves the authenticated user from the request context.
func UserFromContext(ctx context.Context) (ContextUser, bool) {
	u, ok := ctx.Value(userContextKey).(ContextUser)
	return u, ok
}
