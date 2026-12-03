package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"

	"github.com/go-chi/render"
	"github.com/mosimosi228/kit/http_processor"
	"github.com/mosimosi228/kit/iam"
)

// GetAccount читает username и мессенджеры из profile связи с проектом. Запись в IAM не делает.
func GetAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	row, err := client.UpdateAccount(r.Context(), user.ID, iam.UpdateAccount{})
	if err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, accountView(row))
}

// UpdateAccount меняет username и необязательные мессенджеры в profile. Почту не трогает.
func UpdateAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	var req request.AccountName
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	in := iam.UpdateAccount{}
	if req.Username != "" {
		name := req.Username
		in.Username = &name
	}
	if profile := messengerProfile(req); profile != nil {
		in.Profile = profile
	}
	row, err := client.UpdateAccount(r.Context(), user.ID, in)
	if errors.Is(err, iam.ErrConflict) {
		_ = render.Render(w, r, answer.ErrCode(http.StatusConflict, "conflict", "Такое имя уже есть"))
		return
	}
	if err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, accountView(row))
}

func messengerProfile(req request.AccountName) map[string]any {
	if req.Telegram == nil && req.WhatsApp == nil {
		return nil
	}
	out := map[string]any{}
	if req.Telegram != nil {
		out["telegram"] = blankProfile(*req.Telegram)
	}
	if req.WhatsApp != nil {
		out["whatsapp"] = blankProfile(*req.WhatsApp)
	}
	return out
}

func blankProfile(raw string) any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	return raw
}

func accountView(row iam.Account) map[string]string {
	return map[string]string{
		"username": row.Username,
		"telegram": profileString(row.Profile, "telegram"),
		"whatsapp": profileString(row.Profile, "whatsapp"),
	}
}

func profileString(raw json.RawMessage, key string) string {
	if len(bytes.TrimSpace(raw)) == 0 {
		return ""
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return ""
	}
	value, _ := obj[key].(string)
	return strings.TrimSpace(value)
}

// ChangePassword меняет пароль после проверки текущего.
func ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	var req request.PasswordChange
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	if err := client.ChangePassword(r.Context(), user.ID, req.CurrentPassword, req.Password); err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, map[string]string{"status": "ok"})
}

// SetFirstPassword ставит пароль, когда его ещё нет.
func SetFirstPassword(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	var req request.FirstPassword
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	if err := client.SetFirstPassword(r.Context(), user.ID, req.Password); err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, map[string]string{"status": "ok"})
}

// CredentialState отдаёт, есть ли пароль и на каком шаге TOTP.
func CredentialState(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	row, err := client.CredentialState(r.Context(), user.ID)
	if err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// StartTOTP один раз отдаёт секрет и otpauth. Повтор при активном TOTP — конфликт IAM.
func StartTOTP(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	var req request.TOTPStart
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	row, err := client.StartTOTP(r.Context(), user.ID, req.CurrentPassword)
	if err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// ConfirmTOTP включает ожидающий секрет шестизначным кодом.
func ConfirmTOTP(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	var req request.TOTPCode
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	row, err := client.ConfirmTOTP(r.Context(), user.ID, req.Code)
	if err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DisableTOTP снимает TOTP только верным кодом.
func DisableTOTP(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	var req request.TOTPCode
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	row, err := client.DisableTOTP(r.Context(), user.ID, req.Code)
	if err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// SendEmail просит IAM выслать письмо ещё раз. Само письмо DSP не шлёт.
func SendEmail(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUser(w, r)
	if !ok {
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(user.Email) == "" || strings.TrimSpace(client.ProjectID) == "" {
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "validation", "Проверьте почту"))
		return
	}
	err := postIAM(r.Context(), client, "/api/v1/email/confirm/send", map[string]string{
		"email":      user.Email,
		"project_id": client.ProjectID,
	}, false)
	if err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, map[string]string{"status": "accepted"})
}

// ConfirmEmail передаёт токен из письма в IAM. Сам переход по ссылке почту не подтверждает.
func ConfirmEmail(w http.ResponseWriter, r *http.Request) {
	var req request.EmailToken
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	client, ok := iamClient(w, r)
	if !ok {
		return
	}
	if err := postIAM(r.Context(), client, "/api/v1/email/confirm", map[string]string{"token": req.Token}, false); err != nil {
		accountFail(w, r, err)
		return
	}
	answer.JSON(w, r, map[string]string{"status": "confirmed"})
}

func postIAM(ctx context.Context, client *iam.Client, path string, body any, clientHeaders bool) error {
	if client == nil {
		return iam.ErrNotConfigured
	}
	base := strings.TrimRight(strings.TrimSpace(client.Base), "/")
	if base == "" {
		return iam.ErrNotConfigured
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if clientHeaders {
		if client.ClientID != "" {
			req.Header.Set("X-Client-ID", client.ClientID)
		}
		if client.ClientSecret != "" {
			req.Header.Set("X-Client-Secret", client.ClientSecret)
		}
		if client.ProjectID != "" {
			req.Header.Set("X-Project-ID", client.ProjectID)
		}
	}
	httpClient := client.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	limited := *httpClient
	limited.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	res, err := limited.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	payload, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}
	if res.StatusCode >= 400 {
		apiErr := &iam.Error{StatusCode: res.StatusCode}
		if len(payload) > 0 {
			_ = json.Unmarshal(payload, apiErr)
		}
		if apiErr.Status == "" {
			apiErr.Status = http.StatusText(res.StatusCode)
		}
		return apiErr
	}
	return fmt.Errorf("iam: unexpected status %d", res.StatusCode)
}
