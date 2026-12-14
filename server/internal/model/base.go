package model

import (
	"time"

	"gorm.io/gorm"
)

// Base 公共字段：自增主键 + 时间戳。
type Base struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// SoftDelete 软删除字段，查询默认过滤 deleted_at IS NOT NULL 的记录。
type SoftDelete struct {
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// 用户状态
const (
	UserStatusNormal   int8 = 0
	UserStatusDisabled int8 = 1
)

// 好友关系状态
const (
	FriendStatusNormal  int8 = 1
	FriendStatusBlocked int8 = 2
)

// 好友申请状态
const (
	RequestPending  int8 = 0
	RequestAccepted int8 = 1
	RequestRejected int8 = 2
	RequestCanceled int8 = 3
	RequestExpired  int8 = 4
)

// DefaultFriendGroup 未指定分组时的默认分组名。
const DefaultFriendGroup = "我的好友"
