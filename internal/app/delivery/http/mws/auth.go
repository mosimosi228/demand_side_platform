package mws

import (
	"ad-network/demand/internal/app/delivery/http/answer"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/go-chi/render"
	"github.com/mosimosi228/kit/iam"
)

const iamActive = "active"

// User is the person loaded from IAM for this request.
// Role is the primary role from the access token, the same way adexchange reads it.
type User struct {
	iam.User
	Role string
}

// UserCtxParam is the context key for *User. Handlers read it the same way as adexchange.
const UserCtxParam ctxKey = "user"

// HasPermission reports whether the loaded user's role has permission in IAM.
func HasPermission(ctx context.Context, permission string) (bool, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return false, errors.New("user is required")
	}
	client := iam.GetClient()
	if client == nil {
		return false, errors.New("iam client is not configured")
	}
	return client.Allows(ctx, user.Role, permission)
}

// UserFromContext returns the user put there by RequireAuth.
func UserFromContext(ctx context.Context) (*User, bool) {
	if ctx == nil {
		return nil, false
	}
	user, ok := ctx.Value(UserCtxParam).(*User)
	if !ok || user == nil {
		return nil, false
	}
	return user, true
}

// RequireAuth checks the IAM access token, loads the person, and stores *User in the context.
// Hang it on a route the same way as adexchange: r.Use(mws.RequireAuth).
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := iam.BearerToken(r)
		if raw == "" {
			_ = render.Render(w, r, answer.ErrUnauthorized)
			return
		}

		client := iam.GetClient()
		if client == nil {
			_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
			return
		}

		claims, err := client.VerifyClaims(r.Context(), raw)
		if err != nil {
			slog.Debug("iam token rejected", slog.Any("err", err))
			_ = render.Render(w, r, answer.ErrUnauthorized)
			return
		}

		loaded, err := client.GetUser(r.Context(), claims.UserID())
		if errors.Is(err, iam.ErrNotFound) {
			_ = render.Render(w, r, answer.ErrUnauthorized)
			return
		}
		if err != nil {
			_ = render.Render(w, r, answer.ErrBadGateway(fmt.Errorf("iam user: %w", err)))
			return
		}
		if loaded.Status != iamActive || !activeInOrg(loaded, client.OrgID) {
			_ = render.Render(w, r, answer.ErrUnauthorized)
			return
		}

		role := claims.Role()
		if role == "" {
			_ = render.Render(w, r, answer.ErrForbidden)
			return
		}

		user := &User{User: loaded, Role: role}
		ctx := context.WithValue(r.Context(), UserCtxParam, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func activeInOrg(user iam.User, orgID string) bool {
	for _, membership := range user.Memberships {
		if membership.OrgID == orgID && membership.Status == iamActive {
			return true
		}
	}
	return false
}

// RequireRole allows the request when the loaded user's role is one of roles.
// Hang it after RequireAuth: r.With(mws.RequireRole("admin")).
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok || !slices.Contains(roles, user.Role) {
				_ = render.Render(w, r, answer.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequirePermission allows the request when the user's role has every listed permission in IAM.
// Hang it after RequireAuth: r.With(mws.RequirePermission("campaign.write")).
func RequirePermission(permissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok || len(permissions) == 0 {
				_ = render.Render(w, r, answer.ErrForbidden)
				return
			}
			client := iam.GetClient()
			if client == nil {
				_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
				return
			}
			for _, permission := range permissions {
				allowed, err := client.Allows(r.Context(), user.Role, permission)
				if err != nil {
					_ = render.Render(w, r, answer.ErrBadGateway(fmt.Errorf("iam permission: %w", err)))
					return
				}
				if !allowed {
					_ = render.Render(w, r, answer.ErrForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
