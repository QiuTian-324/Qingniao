package dto

import "time"

// UserMe 当前登录用户的完整资料（邮箱、手机号脱敏）。
type UserMe struct {
	UID       string     `json:"uid"`
	Username  string     `json:"username"`
	Nickname  string     `json:"nickname"`
	Avatar    string     `json:"avatar"`
	Email     string     `json:"email"`
	Phone     string     `json:"phone"`
	Gender    int8       `json:"gender"`
	Signature string     `json:"signature"`
	Region    string     `json:"region"`
	CreatedAt time.Time  `json:"createdAt"`
	LastLogin *time.Time `json:"lastLoginAt"`
}

// UserBrief 用户公开信息，用于搜索、申请列表、好友列表。
type UserBrief struct {
	UID       string `json:"uid"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
	Signature string `json:"signature"`
}

// UserCard 资料卡：公开信息 + 与我的关系。
type UserCard struct {
	UserBrief
	Gender    int8   `json:"gender"`
	Region    string `json:"region"`
	Relation  string `json:"relation"`  // none / friend / pending_sent / pending_received / self
	Remark    string `json:"remark"`    // 仅 friend 时有值
	GroupName string `json:"groupName"` // 仅 friend 时有值
}

type SearchUsersResp struct {
	List []UserCard `json:"list"`
}

type UpdateProfileReq struct {
	Nickname  *string `json:"nickname"`
	Avatar    *string `json:"avatar"`
	Gender    *int8   `json:"gender"`
	Signature *string `json:"signature"`
	Region    *string `json:"region"`
}

type ChangePasswordReq struct {
	OldPassword     string `json:"oldPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
	ConfirmPassword string `json:"confirmPassword" binding:"required"`
}
