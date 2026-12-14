package jwt

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

const (
	TypeAccess  = "access"
	TypeRefresh = "refresh"
)

var (
	ErrExpired = errors.New("token 已过期")
	ErrInvalid = errors.New("token 无效")
)

type Claims struct {
	UserID uint64 `json:"uid"`
	UID    string `json:"u"`
	Type   string `json:"typ"`
	jwtlib.RegisteredClaims
}

type Manager struct {
	secret        []byte
	issuer        string
	accessExpire  time.Duration
	refreshExpire time.Duration
}

func NewManager(secret, issuer string, accessExpire, refreshExpire time.Duration) *Manager {
	return &Manager{
		secret:        []byte(secret),
		issuer:        issuer,
		accessExpire:  accessExpire,
		refreshExpire: refreshExpire,
	}
}

func (m *Manager) AccessExpire() time.Duration  { return m.accessExpire }
func (m *Manager) RefreshExpire() time.Duration { return m.refreshExpire }

func newJTI() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(time.Now().String()))[:16]
	}
	return hex.EncodeToString(b)
}

func (m *Manager) sign(userID uint64, uid, typ string, ttl time.Duration) (token, jti string, exp time.Time, err error) {
	now := time.Now()
	exp = now.Add(ttl)
	jti = newJTI()
	claims := Claims{
		UserID: userID,
		UID:    uid,
		Type:   typ,
		RegisteredClaims: jwtlib.RegisteredClaims{
			ID:        jti,
			Issuer:    m.issuer,
			Subject:   uid,
			IssuedAt:  jwtlib.NewNumericDate(now),
			NotBefore: jwtlib.NewNumericDate(now.Add(-time.Minute)),
			ExpiresAt: jwtlib.NewNumericDate(exp),
		},
	}
	t := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	token, err = t.SignedString(m.secret)
	return
}

func (m *Manager) GenerateAccess(userID uint64, uid string) (string, string, time.Time, error) {
	return m.sign(userID, uid, TypeAccess, m.accessExpire)
}

func (m *Manager) GenerateRefresh(userID uint64, uid string) (string, string, time.Time, error) {
	return m.sign(userID, uid, TypeRefresh, m.refreshExpire)
}

func (m *Manager) Parse(tokenStr, expectType string) (*Claims, error) {
	claims := &Claims{}
	// 注意：不把错误包装成业务错误，由调用方决定如何提示
	parsed, err := jwtlib.ParseWithClaims(tokenStr, claims, func(t *jwtlib.Token) (any, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, ErrInvalid
		}
		return m.secret, nil
	}, jwtlib.WithIssuer(m.issuer))
	if err != nil {
		if errors.Is(err, jwtlib.ErrTokenExpired) {
			return nil, ErrExpired
		}
		return nil, ErrInvalid
	}
	if !parsed.Valid {
		return nil, ErrInvalid
	}
	if expectType != "" && claims.Type != expectType {
		return nil, ErrInvalid
	}
	return claims, nil
}
