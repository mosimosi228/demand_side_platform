package handler

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"

	"github.com/go-chi/render"
	"github.com/mosimosi228/kit/http_processor"
	"github.com/mosimosi228/kit/iam"
)

const (
	googleProvider    = "google"
	googleStateCookie = "dsp_google_state"
	googleStateMaxAge = 600
)

var googleRedirect string

// SetGoogleRedirect запоминает адрес возврата Google. Пустая строка прячет кнопку.
func SetGoogleRedirect(raw string) {
	googleRedirect = strings.TrimSpace(raw)
}

// AuthProviders говорит, включён ли вход через Google.
func AuthProviders(w http.ResponseWriter, r *http.Request) {
	answer.JSON(w, r, map[string]bool{"google": googleRedirect != ""})
}

// GoogleStart отправляет браузер в IAM. Секрет клиента в адрес не попадает.
func GoogleStart(w http.ResponseWriter, r *http.Request) {
	if googleRedirect == "" {
		_ = render.Render(w, r, answer.ErrCode(http.StatusNotFound, "not_found", "Google не настроен"))
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	roleID, err := roleIDByName(r.Context(), client, defaultRole)
	if err != nil {
		iamFail(w, r, err)
		return
	}
	state, err := newOAuthState()
	if err != nil {
		_ = render.Render(w, r, answer.ErrInternalError(err))
		return
	}
	loc, err := client.OAuthStartURL(iam.OAuthStart{
		Provider:    googleProvider,
		RedirectURI: googleRedirect,
		State:       state,
		RoleID:      roleID,
	})
	if err != nil {
		iamFail(w, r, err)
		return
	}
	setGoogleState(w, r, state)
	http.Redirect(w, r, loc, http.StatusFound)
}

// GoogleToken меняет одноразовый code на пару токенов, если state совпал с cookie.
func GoogleToken(w http.ResponseWriter, r *http.Request) {
	var req request.GoogleToken
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	cookie, err := r.Cookie(googleStateCookie)
	saved := ""
	if err == nil && cookie != nil {
		saved = cookie.Value
	}
	clearGoogleState(w, r)
	if !stateMatches(saved, req.State) {
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "invalid_grant", "Сессия входа устарела"))
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	tokens, err := client.ExchangeOAuthCode(r.Context(), req.Code)
	if err != nil {
		iamFail(w, r, err)
		return
	}
	answer.JSON(w, r, tokensOf(tokens))
}

func newOAuthState() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func stateMatches(saved, got string) bool {
	if saved == "" || len(saved) != len(got) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(saved), []byte(got)) == 1
}

func setGoogleState(w http.ResponseWriter, r *http.Request, state string) {
	http.SetCookie(w, &http.Cookie{
		Name:     googleStateCookie,
		Value:    state,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   requestHTTPS(r),
		MaxAge:   googleStateMaxAge,
	})
}

func clearGoogleState(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     googleStateCookie,
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   requestHTTPS(r),
		MaxAge:   -1,
	})
}

func requestHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}
