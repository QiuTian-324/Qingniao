package dto

import "time"

// ReplyPreview 被引用消息的摘要，服务端解析后直接下发，避免前端为引用再拉一次详情。
type ReplyPreview struct {
	ID         uint64 `json:"id"`
	SenderUID  string `json:"senderUid"`
	SenderName string `json:"senderName"`
	MsgType    int8   `json:"msgType"`
	Preview    string `json:"preview"`
}

// MessageItem 消息响应体（用户字段对外用 UID）。
type MessageItem struct {
	ID             uint64         `json:"id"`
	ConversationID uint64         `json:"conversationId"`
	SenderUID      string         `json:"senderUid"`
	SenderName     string         `json:"senderName"`
	SenderAvatar   string         `json:"senderAvatar"`
	ClientMsgID    string         `json:"clientMsgId"`
	Seq            uint64         `json:"seq"`
	MsgType        int8           `json:"msgType"`
	Content        string         `json:"content"`
	Extra          map[string]any `json:"extra"`
	ReplyTo        *uint64        `json:"replyTo"`
	ReplyPreview   *ReplyPreview  `json:"replyPreview,omitempty"`
	Status         int8           `json:"status"`
	CreatedAt      time.Time      `json:"createdAt"`
}

// ConversationItem 会话列表 / 详情响应体。
type ConversationItem struct {
	ID          uint64       `json:"id"`
	Type        int8         `json:"type"`
	Name        string       `json:"name"`
	Avatar      string       `json:"avatar"`
	OwnerUID    string       `json:"ownerUid"`
	PeerUID     string       `json:"peerUid"`
	MemberCount int          `json:"memberCount"`
	UnreadCount int          `json:"unreadCount"`
	Pinned      bool         `json:"pinned"`
	Mute        bool         `json:"mute"`
	Draft       string       `json:"draft"`
	LastReadSeq uint64       `json:"lastReadSeq"`
	LastMessage *MessageItem `json:"lastMessage"`
	LastMsgAt   *time.Time   `json:"lastMsgAt"`
	CreatedAt   time.Time    `json:"createdAt"`
}

type ConversationListResp struct {
	Total int                `json:"total"`
	List  []ConversationItem `json:"list"`
}

type CreateDirectReq struct {
	ToUID string `json:"toUid" binding:"required,max=32"`
}

type CreateConversationGroupReq struct {
	Name       string   `json:"name" binding:"required,max=64"`
	MemberUIDs []string `json:"memberUids" binding:"required,min=1,max=199"`
}

type UpdateConversationReq struct {
	Name   *string `json:"name" binding:"omitempty,max=64"`
	Avatar *string `json:"avatar" binding:"omitempty,max=255"`
	Pinned *bool   `json:"pinned"`
	Mute   *bool   `json:"mute"`
	Draft  *string `json:"draft" binding:"omitempty,max=500"`
}

type MessageQuery struct {
	PageQuery
	AfterSeq uint64 `form:"afterSeq"`
	BeforeID uint64 `form:"beforeId"`
}

type MessageListResp struct {
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
	List     []MessageItem `json:"list"`
}

type SendMessageReq struct {
	ClientMsgID string         `json:"clientMsgId" binding:"required,max=64"`
	MsgType     int8           `json:"msgType" binding:"required,oneof=1 2 3 4 5 6"`
	Content     string         `json:"content" binding:"max=10000"`
	Extra       map[string]any `json:"extra"`
	ReplyTo     *uint64        `json:"replyTo"`
	AtUIDs      []string       `json:"atUids"`
}

type ReadReq struct {
	LastReadSeq uint64 `json:"lastReadSeq"`
}

type MessageSearchQuery struct {
	PageQuery
	Keyword        string `form:"keyword" binding:"required"`
	ConversationID uint64 `form:"conversationId" binding:"required"`
}

type MemberItem struct {
	UID      string `json:"uid"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Role     int8   `json:"role"`
}

type MemberListResp struct {
	List []MemberItem `json:"list"`
}

type InviteMembersReq struct {
	MemberUIDs []string `json:"memberUids" binding:"required,min=1,max=199"`
}

type UpdateMemberReq struct {
	Role int8 `json:"role" binding:"required,oneof=0 1 2"`
}

type ForwardReq struct {
	ConversationIDs []uint64 `json:"conversationIds" binding:"required,min=1"`
}

type ForwardResp struct {
	SuccessCount int           `json:"successCount"`
	FailedIDs    []uint64      `json:"failedIds"`
	Messages     []MessageItem `json:"messages"`
}

// ---- 文件 ----

type FileItem struct {
	Hash     string `json:"hash"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumbUrl"`
	Size     int64  `json:"size"`
	Mime     string `json:"mime"`
	Kind     int8   `json:"kind"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Duration int    `json:"duration"`
}

type FileCheckReq struct {
	Hash string `json:"hash" binding:"required,len=64"`
	Size int64  `json:"size" binding:"gte=0"`
	Mime string `json:"mime" binding:"omitempty,max=64"`
}

type FileCheckResp struct {
	Hit  bool      `json:"hit"`
	File *FileItem `json:"file"`
}
