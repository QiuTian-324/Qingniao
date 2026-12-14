package model

import "time"

// Friendship 好友关系，双向双行：A→B 与 B→A 各一条，各自保存自己的备注与分组。
type Friendship struct {
	Base
	SoftDelete

	UserID    uint64 `gorm:"uniqueIndex:uk_friend_pair;not null" json:"userId"`
	FriendID  uint64 `gorm:"uniqueIndex:uk_friend_pair;not null" json:"friendId"`
	Remark    string `gorm:"size:32;not null;default:''" json:"remark"`
	GroupName string `gorm:"size:32;not null;default:'我的好友';index:idx_friend_group" json:"groupName"`
	IsStar    bool   `gorm:"not null;default:false" json:"isStar"`
	Status    int8   `gorm:"not null;default:1" json:"status"`
}

func (Friendship) TableName() string { return "friendships" }

// FriendRequest 好友申请。同一对用户同时只允许一条 pending 记录（应用层保证）。
type FriendRequest struct {
	Base

	FromUserID uint64     `gorm:"not null;index:idx_req_from,priority:1;index:idx_req_pair,priority:1" json:"fromUserId"`
	ToUserID   uint64     `gorm:"not null;index:idx_req_to,priority:1;index:idx_req_pair,priority:2" json:"toUserId"`
	Message    string     `gorm:"size:140;not null;default:''" json:"message"`
	Remark     string     `gorm:"size:32;not null;default:''" json:"remark"`
	Source     string     `gorm:"size:16;not null;default:'search'" json:"source"`
	Status     int8       `gorm:"not null;default:0;index:idx_req_to,priority:2;index:idx_req_from,priority:2" json:"status"`
	HandledAt  *time.Time `json:"handledAt"`
}

func (FriendRequest) TableName() string { return "friend_requests" }

// FriendGroup 用户自定义的好友分组。默认分组「我的好友」不落表，用常量表示。
type FriendGroup struct {
	Base
	UserID uint64 `gorm:"uniqueIndex:uk_user_group_name;not null" json:"userId"`
	Name   string `gorm:"size:32;not null;uniqueIndex:uk_user_group_name" json:"name"`
	Sort   int    `gorm:"not null;default:0" json:"sort"`
}

func (FriendGroup) TableName() string { return "friend_groups" }
