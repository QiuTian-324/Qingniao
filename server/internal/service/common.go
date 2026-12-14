package service

import (
	"crypto/rand"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/model"
	"im/server/internal/pkg/errcode"
)

// Pusher 实时推送能力，由 ws.Hub 实现。service 只依赖接口，避免循环引用。
type Pusher interface {
	Push(uid string, event string, data any)
}

var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{4,20}$`)
	hasLetter  = regexp.MustCompile(`[A-Za-z]`)
	hasDigit   = regexp.MustCompile(`[0-9]`)
)

// uid 字母表去掉了 0/o/1/l/i 等易混字符。
const uidAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"

func genUID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "u_000000"
	}
	for i := range b {
		b[i] = uidAlphabet[int(b[i])%len(uidAlphabet)]
	}
	return "u_" + string(b)
}

func isDuplicated(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate entry") || strings.Contains(msg, "unique constraint")
}

func validateUsername(u string) *errcode.Error {
	if !usernameRe.MatchString(u) {
		return errcode.ErrParam.WithMsg("用户名需为 4-20 位字母、数字或下划线")
	}
	return nil
}

func validatePassword(p string) *errcode.Error {
	if len(p) < 8 || len(p) > 32 {
		return errcode.ErrParam.WithMsg("密码长度需为 8-32 位")
	}
	if !hasLetter.MatchString(p) || !hasDigit.MatchString(p) {
		return errcode.ErrParam.WithMsg("密码需同时包含字母和数字")
	}
	return nil
}

func validateNickname(n string) *errcode.Error {
	l := len([]rune(strings.TrimSpace(n)))
	if l < 1 || l > 20 {
		return errcode.ErrParam.WithMsg("昵称需为 1-20 个字符")
	}
	return nil
}

func toUserMe(u *model.User) *dto.UserMe {
	return &dto.UserMe{
		UID:       u.UID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Avatar:    u.Avatar,
		Email:     maskEmail(u.Email),
		Phone:     maskPhone(u.Phone),
		Gender:    u.Gender,
		Signature: u.Signature,
		Region:    u.Region,
		CreatedAt: u.CreatedAt,
		LastLogin: u.LastLoginAt,
	}
}

func toUserBrief(u *model.User) dto.UserBrief {
	return dto.UserBrief{
		UID:       u.UID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Avatar:    u.Avatar,
		Signature: u.Signature,
	}
}

func maskEmail(p *string) string {
	if p == nil || *p == "" {
		return ""
	}
	s := *p
	at := strings.Index(s, "@")
	if at <= 0 {
		return s
	}
	name, domain := s[:at], s[at:]
	if len(name) <= 1 {
		return "*" + domain
	}
	return name[:1] + strings.Repeat("*", 3) + domain
}

func maskPhone(p *string) string {
	if p == nil || *p == "" {
		return ""
	}
	s := *p
	if len(s) < 7 {
		return strings.Repeat("*", len(s))
	}
	return s[:3] + "****" + s[len(s)-4:]
}

// CurrentUser 从 gin.Context 取出认证中间件写入的身份信息。
type CurrentUser struct {
	ID  uint64
	UID string
	JTI string
}

const (
	CtxUserID = "auth.userID"
	CtxUID    = "auth.uid"
	CtxJTI    = "auth.jti"
)

func MustUser(c *gin.Context) CurrentUser {
	id, _ := c.Get(CtxUserID)
	uid, _ := c.Get(CtxUID)
	jti, _ := c.Get(CtxJTI)
	cu := CurrentUser{}
	if v, ok := id.(uint64); ok {
		cu.ID = v
	}
	if v, ok := uid.(string); ok {
		cu.UID = v
	}
	if v, ok := jti.(string); ok {
		cu.JTI = v
	}
	return cu
}
