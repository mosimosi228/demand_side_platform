package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/budget"

	"github.com/go-chi/render"
	"github.com/mosimosi228/kit/http_processor"
	"github.com/mosimosi228/kit/iam"
)

const defaultRole = "user"

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// Register создаёт человека в IAM и всегда выдаёт роль с именем user.
func Register(w http.ResponseWriter, r *http.Request) {
	var req request.Register
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client := iam.GetClient()
	if client == nil {
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
		return
	}
	roleID, err := roleIDByName(r.Context(), client, defaultRole)
	if err != nil {
		iamFail(w, r, err)
		return
	}
	tokens, err := client.RegisterWith(r.Context(), iam.RegisterRequest{
		Email:    req.Email,
		Password: req.Password,
		RoleID:   roleID,
	})
	if err != nil {
		iamFail(w, r, err)
		return
	}
	answer.JSON(w, r, tokensOf(tokens))
}

// Login меняет email и пароль на пару токенов IAM. Client secret остаётся на сервере.
func Login(w http.ResponseWriter, r *http.Request) {
	var req request.Login
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client := iam.GetClient()
	if client == nil {
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
		return
	}
	tokens, err := client.LoginWith(r.Context(), req.Email, req.Password, req.Code)
	if err != nil {
		iamFail(w, r, err)
		return
	}
	answer.JSON(w, r, tokensOf(tokens))
}

// Refresh ротирует refresh-токен.
func Refresh(w http.ResponseWriter, r *http.Request) {
	var req request.Refresh
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client := iam.GetClient()
	if client == nil {
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
		return
	}
	tokens, err := client.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		iamFail(w, r, err)
		return
	}
	answer.JSON(w, r, tokensOf(tokens))
}

// Logout отзывает сессию IAM. Уже отозванный refresh всё равно считается выходом.
func Logout(w http.ResponseWriter, r *http.Request) {
	var req request.Refresh
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client := iam.GetClient()
	if client == nil {
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
		return
	}
	err := client.Logout(r.Context(), req.RefreshToken)
	if err != nil && !errors.Is(err, iam.ErrInvalidGrant) && !errors.Is(err, iam.ErrNotFound) {
		iamFail(w, r, err)
		return
	}
	answer.JSON(w, r, map[string]string{"status": "ok"})
}

// Me возвращает человека, загруженного RequireAuth.
func Me(w http.ResponseWriter, r *http.Request) {
	user, ok := mws.UserFromContext(r.Context())
	if !ok {
		_ = render.Render(w, r, answer.ErrUnauthorized)
		return
	}
	client := iam.GetClient()
	if client == nil {
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
		return
	}
	permissions, err := permissionsOf(r.Context(), client, user.Role)
	if err != nil {
		iamFail(w, r, err)
		return
	}
	answer.JSON(w, r, map[string]any{
		"id":             user.ID,
		"email":          user.Email,
		"email_verified": user.EmailVerified,
		"username":       user.Username,
		"role":           user.Role,
		"status":         user.Status,
		"permissions":    permissions,
		"public_origin":  budget.PublicOrigin(),
	})
}

func permissionsOf(ctx context.Context, client *iam.Client, roleName string) ([]string, error) {
	const pageSize = 100
	out := make([]string, 0)
	for page := 1; ; page++ {
		part, err := client.ListRolePermissions(ctx, iam.ListRolePermissionsFilter{
			RoleName: roleName,
			Page:     page,
			Limit:    pageSize,
		})
		if err != nil {
			return nil, err
		}
		for _, row := range part.Lists {
			if row.Permission != "" {
				out = append(out, row.Permission)
			}
		}
		if len(part.Lists) == 0 || int64(page*pageSize) >= part.Total {
			return out, nil
		}
	}
}

func roleIDByName(ctx context.Context, client *iam.Client, name string) (string, error) {
	const pageSize = 100
	for page := 1; ; page++ {
		out, err := client.ListRoles(ctx, page, pageSize)
		if err != nil {
			return "", err
		}
		for _, role := range out.Lists {
			if role.Name == name {
				return role.ID, nil
			}
		}
		if len(out.Lists) == 0 || int64(page*pageSize) >= out.Total {
			return "", fmt.Errorf("%w: role %s", iam.ErrNotFound, name)
		}
	}
}

func tokensOf(tokens iam.Tokens) tokenResponse {
	kind := tokens.TokenType
	if kind == "" {
		kind = "Bearer"
	}
	return tokenResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    kind,
		ExpiresIn:    tokens.ExpiresIn,
	}
}

func iamFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, iam.ErrInvalidGrant), errors.Is(err, iam.ErrValidation):
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "invalid_grant", iamMessage(err, "Неверная почта или пароль")))
	case errors.Is(err, iam.ErrConflict):
		_ = render.Render(w, r, answer.ErrCode(http.StatusConflict, "conflict", "Такая почта уже есть"))
	case errors.Is(err, iam.ErrNotFound):
		slog.Error("iam role missing", "err", err)
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("роль user не найдена")))
	default:
		slog.Error("iam auth failed", "err", err)
		_ = render.Render(w, r, answer.ErrBadGateway(errors.New("IAM недоступен")))
	}
}

func iamClient(w http.ResponseWriter, r *http.Request) (*iam.Client, bool) {
	client := iam.GetClient()
	if client == nil {
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
		return nil, false
	}
	return client, true
}

func sessionUser(w http.ResponseWriter, r *http.Request) (*mws.User, bool) {
	user, ok := mws.UserFromContext(r.Context())
	if !ok || user == nil || user.ID == "" {
		_ = render.Render(w, r, answer.ErrUnauthorized)
		return nil, false
	}
	return user, true
}

func accountFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, iam.ErrInvalidGrant):
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "invalid_grant", "Неверный пароль или код"))
	case errors.Is(err, iam.ErrValidation):
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "validation", iamMessage(err, "Проверьте поля")))
	case errors.Is(err, iam.ErrConflict):
		_ = render.Render(w, r, answer.ErrCode(http.StatusConflict, "conflict", iamMessage(err, "Уже занято")))
	case errors.Is(err, iam.ErrNotFound):
		_ = render.Render(w, r, answer.ErrCode(http.StatusNotFound, "not_found", "Не найдено"))
	default:
		slog.Error("iam account failed", "err", err)
		_ = render.Render(w, r, answer.ErrBadGateway(errors.New("IAM недоступен")))
	}
}

func iamMessage(err error, fallback string) string {
	var apiErr *iam.Error
	if errors.As(err, &apiErr) && apiErr.Message != "" && apiErr.Code != "" && apiErr.Code != iam.CodeInvalidGrant {
		return apiErr.Message
	}
	return fallback
}
