package dto

// ---- 请求 ----

type RegisterReq struct {
	Username        string `json:"username" binding:"required"`
	Nickname        string `json:"nickname" binding:"required"`
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirmPassword" binding:"required"`
	Email           string `json:"email"`
}

type LoginReq struct {
	Account     string `json:"account" binding:"required"`
	Password    string `json:"password" binding:"required"`
	CaptchaID   string `json:"captchaId"`
	CaptchaCode string `json:"captchaCode"`
	RememberMe  bool   `json:"rememberMe"`
}

type RefreshReq struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type LogoutReq struct {
	RefreshToken string `json:"refreshToken"`
}

// ---- 响应 ----

type CaptchaResp struct {
	CaptchaID string `json:"captchaId"`
	Image     string `json:"image"`
	Enabled   bool   `json:"enabled"`
}

type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"` // access token 有效秒数
}

type AuthResp struct {
	TokenPair
	User *UserMe `json:"user"`
}

type UsernameAvailableResp struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
}
