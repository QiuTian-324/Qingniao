package dto

import "time"

// FriendItem 好友列表条目。
type FriendItem struct {
	UID       string    `json:"uid"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	Remark    string    `json:"remark"`
	Avatar    string    `json:"avatar"`
	Signature string    `json:"signature"`
	GroupName string    `json:"groupName"`
	IsStar    bool      `json:"isStar"`
	Online    bool      `json:"online"`
	CreatedAt time.Time `json:"createdAt"`
}

type FriendGroup struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Sort  int    `json:"sort"`
}

type FriendListResp struct {
	Total  int           `json:"total"`
	Groups []FriendGroup `json:"groups"`
	List   []FriendItem  `json:"list"`
}

// GroupListResp 分组管理列表（含默认分组）。
type GroupListResp struct {
	Groups []FriendGroup `json:"groups"`
}

type CreateGroupReq struct {
	Name string `json:"name" binding:"required"`
}

type RenameGroupReq struct {
	NewName string `json:"newName" binding:"required"`
}

type MoveFriendsReq struct {
	UIDs      []string `json:"uids" binding:"required"`
	GroupName string   `json:"groupName" binding:"required"`
}

type MoveFriendsResp struct {
	SuccessCount int      `json:"successCount"`
	FailedUIDs   []string `json:"failedUids"`
}

// BlockedItem 黑名单条目。
type BlockedItem struct {
	UID       string    `json:"uid"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	BlockedAt time.Time `json:"blockedAt"`
}

type BlockedListResp struct {
	Total int           `json:"total"`
	List  []BlockedItem `json:"list"`
}

type UpdateFriendReq struct {
	Remark    *string `json:"remark"`
	GroupName *string `json:"groupName"`
	IsStar    *bool   `json:"isStar"`
}

type CreateFriendReq struct {
	ToUID   string `json:"toUid" binding:"required"`
	Message string `json:"message"`
	Remark  string `json:"remark"`
}

type CreateFriendResp struct {
	RequestID uint64    `json:"requestId"`
	Status    int8      `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

// FriendRequestItem 好友申请条目。User 是"对方"。
type FriendRequestItem struct {
	ID        uint64    `json:"id"`
	Direction string    `json:"direction"` // received / sent
	Status    int8      `json:"status"`
	Message   string    `json:"message"`
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"createdAt"`
	User      UserBrief `json:"user"`
}

type FriendRequestListResp struct {
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
	List     []FriendRequestItem `json:"list"`
}

type FriendRequestQuery struct {
	PageQuery
	Type   string `form:"type"`   // received / sent
	Status string `form:"status"` // "" 全部 / "0" / "1" ...
}

type AcceptFriendReq struct {
	Remark    string `json:"remark"`
	GroupName string `json:"groupName"`
}

type AcceptFriendResp struct {
	Friend FriendItem `json:"friend"`
}

type BatchAcceptReq struct {
	IDs []uint64 `json:"ids" binding:"required"`
}

type BatchAcceptResp struct {
	SuccessCount int      `json:"successCount"`
	FailedIDs    []uint64 `json:"failedIds"`
	Friends      []FriendItem `json:"friends"`
}

type UnreadResp struct {
	PendingReceived int64 `json:"pendingReceived"`
}
