package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"im/server/internal/cache"
	"im/server/internal/dto"
	"im/server/internal/model"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/hash"
	"im/server/internal/pkg/jwt"
	"im/server/internal/repository"
)

const (
	loginFailWindow = 15 * time.Minute
	loginFailLock   = 5 // 失败 5 次锁定
	loginFailCaptcha = 3 // 失败 3 次后强制验证码
)

type AuthService struct {
	users   *repository.UserRepo
	cache   *cache.Client
	captcha *cache.Captcha
	tm      *jwt.Manager
	log     *slog.Logger
}

func NewAuthService(users *repository.UserRepo, c *cache.Client, cp *cache.Captcha, tm *jwt.Manager, log *slog.Logger) *AuthService {
	return &AuthService{users: users, cache: c, captcha: cp, tm: tm, log: log}
}

func (s *AuthService) Captcha() (*dto.CaptchaResp, error) {
	id, b64, err := s.captcha.Generate()
	if err != nil {
		s.log.Error("generate captcha failed", "err", err)
		return nil, errcode.ErrInternal
	}
	return &dto.CaptchaResp{CaptchaID: id, Image: b64, Enabled: true}, nil
}

func (s *AuthService) CheckUsername(ctx context.Context, username string) *dto.UsernameAvailableResp {
	username = strings.TrimSpace(username)
	if e := validateUsername(username); e != nil {
		return &dto.UsernameAvailableResp{Available: false, Reason: e.Msg}
	}
	exists, err := s.users.ExistsUsername(ctx, username)
	if err != nil {
		s.log.Error("check username failed", "err", err)
		return &dto.UsernameAvailableResp{Available: false, Reason: "校验失败，请稍后再试"}
	}
	if exists {
		return &dto.UsernameAvailableResp{Available: false, Reason: "该用户名已被占用"}
	}
	return &dto.UsernameAvailableResp{Available: true}
}

func (s *AuthService) Register(ctx context.Context, req *dto.RegisterReq) (*dto.AuthResp, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Email = strings.TrimSpace(req.Email)

	if e := validateUsername(req.Username); e != nil {
		return nil, e
	}
	if e := validateNickname(req.Nickname); e != nil {
		return nil, e
	}
	if e := validatePassword(req.Password); e != nil {
		return nil, e
	}
	if req.Password != req.ConfirmPassword {
		return nil, errcode.ErrParam.WithMsg("两次输入的密码不一致")
	}
	if req.Email != "" && !strings.Contains(req.Email, "@") {
		return nil, errcode.ErrParam.WithMsg("邮箱格式不正确")
	}

	exists, err := s.users.ExistsUsername(ctx, req.Username)
	if err != nil {
		s.log.Error("check username failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if exists {
		return nil, errcode.ErrUsernameTaken
	}
	if req.Email != "" {
		if dup, err := s.users.ExistsEmail(ctx, req.Email); err == nil && dup {
			return nil, errcode.ErrAccountConflict
		}
	}

	pwdHash, err := hash.Password(req.Password)
	if err != nil {
		s.log.Error("hash password failed", "err", err)
		return nil, errcode.ErrInternal
	}

	user := &model.User{
		UID:          genUID(),
		Username:     req.Username,
		Nickname:     req.Nickname,
		PasswordHash: pwdHash,
		Status:       model.UserStatusNormal,
	}
	if req.Email != "" {
		email := req.Email
		user.Email = &email
	}

	// uid 随机生成，极小概率碰撞，重试 3 次
	created := false
	for i := 0; i < 3 && !created; i++ {
		if err := s.users.Create(ctx, user); err != nil {
			if isDuplicated(err) && strings.Contains(strings.ToLower(err.Error()), "uid") {
				user.UID = genUID()
				continue
			}
			s.log.Error("create user failed", "err", err, "username", req.Username)
			if isDuplicated(err) {
				return nil, errcode.ErrUsernameTaken
			}
			return nil, errcode.ErrInternal
		}
		created = true
	}
	if !created {
		return nil, errcode.ErrInternal
	}

	_ = s.users.TouchLastLogin(ctx, user.ID)
	user.LastLoginAt = ptrTime(time.Now())

	resp, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}
	s.log.Info("user registered", "uid", user.UID, "username", user.Username)
	return resp, nil
}

func (s *AuthService) Login(ctx context.Context, req *dto.LoginReq) (*dto.AuthResp, error) {
	account := strings.TrimSpace(req.Account)
	if account == "" || req.Password == "" {
		return nil, errcode.ErrParam.WithMsg("请输入账号和密码")
	}

	failCount := s.cache.LoginFailCount(ctx, account)
	if failCount >= loginFailLock {
		return nil, errcode.ErrLoginLocked
	}
	// 连续失败达到阈值后才要求验证码，正常登录不打扰用户
	if failCount >= loginFailCaptcha {
		if !s.captcha.Verify(req.CaptchaID, req.CaptchaCode) {
			return nil, errcode.ErrCaptchaInvalid
		}
	}

	user, err := s.users.FindByAccount(ctx, account)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			_, _ = s.cache.IncrLoginFail(ctx, account, loginFailWindow)
			return nil, errcode.ErrWrongPassword
		}
		s.log.Error("find user failed", "err", err)
		return nil, errcode.ErrInternal
	}

	if !hash.Verify(user.PasswordHash, req.Password) {
		n, _ := s.cache.IncrLoginFail(ctx, account, loginFailWindow)
		s.log.Warn("login failed", "account", account, "failCount", n)
		return nil, errcode.ErrWrongPassword
	}

	if user.IsDisabled() {
		return nil, errcode.ErrUserDisabled
	}

	s.cache.ResetLoginFail(ctx, account)
	_ = s.users.TouchLastLogin(ctx, user.ID)
	user.LastLoginAt = ptrTime(time.Now())

	return s.issueTokens(ctx, user)
}

func (s *AuthService) Refresh(ctx context.Context, req *dto.RefreshReq) (*dto.TokenPair, error) {
	claims, err := s.tm.Parse(req.RefreshToken, jwt.TypeRefresh)
	if err != nil {
		return nil, errcode.ErrTokenInvalid
	}
	if !s.cache.RefreshValid(ctx, claims.UID, claims.ID) {
		return nil, errcode.ErrTokenInvalid
	}
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return nil, errcode.ErrTokenInvalid
		}
		s.log.Error("refresh find user failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if user.IsDisabled() {
		return nil, errcode.ErrUserDisabled
	}

	resp, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}
	return &resp.TokenPair, nil
}

func (s *AuthService) Logout(ctx context.Context, cu CurrentUser) {
	if cu.UID != "" {
		_ = s.cache.RevokeRefresh(ctx, cu.UID)
	}
	if cu.JTI != "" {
		// access token 剩余寿命上限即配置的有效期，直接按有效期拉黑
		_ = s.cache.BlacklistAccess(ctx, cu.JTI, s.tm.AccessExpire())
	}
}

// issueTokens 签发 access + refresh，并把 refresh 写入白名单（单用户单会话）。
func (s *AuthService) issueTokens(ctx context.Context, u *model.User) (*dto.AuthResp, error) {
	access, _, accessExp, err := s.tm.GenerateAccess(u.ID, u.UID)
	if err != nil {
		s.log.Error("sign access token failed", "err", err)
		return nil, errcode.ErrInternal
	}
	refresh, refreshJTI, refreshExp, err := s.tm.GenerateRefresh(u.ID, u.UID)
	if err != nil {
		s.log.Error("sign refresh token failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if err := s.cache.SaveRefresh(ctx, u.UID, refreshJTI, time.Until(refreshExp)); err != nil {
		s.log.Error("save refresh token failed", "err", err)
		return nil, errcode.ErrInternal
	}

	return &dto.AuthResp{
		TokenPair: dto.TokenPair{
			AccessToken:  access,
			RefreshToken: refresh,
			ExpiresIn:    int64(time.Until(accessExp).Seconds()),
		},
		User: toUserMe(u),
	}, nil
}

func ptrTime(t time.Time) *time.Time { return &t }
