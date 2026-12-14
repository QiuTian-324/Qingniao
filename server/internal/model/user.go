package model

import "time"

// User 账号主体。对外只暴露 UID，不暴露自增 ID。
type User struct {
	Base
	SoftDelete

	UID          string  `gorm:"size:16;uniqueIndex:uk_users_uid;not null" json:"uid"`
	Username     string  `gorm:"size:32;uniqueIndex:uk_users_username;not null" json:"username"`
	Email        *string `gorm:"size:128;uniqueIndex:uk_users_email" json:"email"`
	Phone        *string `gorm:"size:20;uniqueIndex:uk_users_phone" json:"phone"`
	PasswordHash string  `gorm:"size:72;not null" json:"-"`
	Nickname     string  `gorm:"size:32;index:idx_users_nickname;not null" json:"nickname"`
	Avatar       string  `gorm:"size:255;not null;default:''" json:"avatar"`
	Gender       int8    `gorm:"not null;default:0" json:"gender"` // 0 未知 1 男 2 女
	Signature    string  `gorm:"size:140;not null;default:''" json:"signature"`
	Region       string  `gorm:"size:64;not null;default:''" json:"region"`
	Status       int8    `gorm:"not null;default:0" json:"status"`
	LastLoginAt  *time.Time `json:"lastLoginAt"`
}

func (User) TableName() string { return "users" }

func (u *User) IsDisabled() bool { return u.Status == UserStatusDisabled }
