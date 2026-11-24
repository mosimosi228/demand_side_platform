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

// User — человек, загруженный из IAM для этого запроса.
// Role — основная роль из access-токена, так же, как её читает adexchange.
type User struct {
	iam.User
	Role string
}

// UserCtxParam — ключ контекста для *User. Обработчики читают его так же, как adexchange.
const UserCtxParam ctxKey = "user"

// HasPermission сообщает, есть ли у роли загруженного пользователя право в IAM.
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

// UserFromContext возвращает пользователя, которого положил RequireAuth.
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

// RequireAuth проверяет access-токен IAM, загружает человека и кладёт *User в контекст.
// Вешать на маршрут так же, как в adexchange: r.Use(mws.RequireAuth).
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

// RequireRole пропускает запрос, если роль загруженного пользователя входит в roles.
// Вешать после RequireAuth: r.With(mws.RequireRole("admin")).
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

// RequirePermission пропускает запрос, если у роли пользователя есть каждое перечисленное право в IAM.
// Вешать после RequireAuth: r.With(mws.RequirePermission("campaign.write")).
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
