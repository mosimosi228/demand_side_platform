package request

type Register struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=255"`
}

type Login struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=255"`
	Code     string `json:"code" validate:"omitempty,len=6,numeric"`
}

type Refresh struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type AccountName struct {
	Username string  `json:"username" validate:"omitempty,min=2,max=64"`
	Telegram *string `json:"telegram" validate:"omitempty,max=128"`
	WhatsApp *string `json:"whatsapp" validate:"omitempty,max=128"`
}

type PasswordChange struct {
	CurrentPassword string `json:"current_password" validate:"required,min=1,max=72"`
	Password        string `json:"password" validate:"required,min=8,max=72"`
}

type FirstPassword struct {
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type TOTPStart struct {
	CurrentPassword string `json:"current_password" validate:"required,min=1,max=72"`
}

type TOTPCode struct {
	Code string `json:"code" validate:"required,len=6,numeric"`
}

type EmailToken struct {
	Token string `json:"token" validate:"required"`
}

type GoogleToken struct {
	Code  string `json:"code" validate:"required"`
	State string `json:"state" validate:"required"`
}
