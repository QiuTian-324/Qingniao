package model

import "time"

// 会话类型
const (
	ConversationDirect int8 = 1
	ConversationGroup  int8 = 2
)

// 会话成员角色
const (
	MemberRoleNormal int8 = 0
	MemberRoleOwner  int8 = 1
	MemberRoleAdmin  int8 = 2
)

// 消息类型：1 文本 2 图片 3 文件 4 语音 5 系统 6 分享卡
const (
	MsgText   int8 = 1
	MsgImage  int8 = 2
	MsgFile   int8 = 3
	MsgVoice  int8 = 4
	MsgSystem int8 = 5
	MsgShare  int8 = 6
)

// 消息状态
const (
	MsgStatusRecalled  int8 = 0
	MsgStatusNormal    int8 = 1
	MsgStatusReviewing int8 = 2
)

// 文件类型：1 图片 2 文件 3 语音
const (
	FileKindImage int8 = 1
	FileKindFile  int8 = 2
	FileKindVoice int8 = 3
)

// Conversation 会话（单聊 / 群聊）。
type Conversation struct {
	Base
	Type       int8       `gorm:"type:tinyint" json:"type"`
	Name       string     `gorm:"type:varchar(64)" json:"name"`
	Avatar     string     `gorm:"type:varchar(255)" json:"avatar"`
	OwnerID    *uint64    `json:"ownerId"`
	LastMsgID  *uint64    `json:"lastMsgId"`
	LastMsgAt  *time.Time `json:"lastMsgAt"`
	LastMsgSeq uint64     `gorm:"default:0" json:"lastMsgSeq"`
}

func (Conversation) TableName() string { return "conversations" }

// ConversationMember 会话成员（单聊两人，群聊多人）。
type ConversationMember struct {
	Base
	ConversationID uint64     `gorm:"uniqueIndex:uk_conv_user,priority:1;index:idx_user_conv,priority:2" json:"conversationId"`
	UserID         uint64     `gorm:"uniqueIndex:uk_conv_user,priority:2;index:idx_user_conv,priority:1" json:"userId"`
	Role           int8       `gorm:"type:tinyint;default:0" json:"role"`
	UnreadCount    int        `gorm:"default:0" json:"unreadCount"`
	LastReadMsgID  *uint64    `json:"lastReadMsgId"`
	LastReadSeq    uint64     `gorm:"default:0" json:"lastReadSeq"`
	Mute           bool       `gorm:"default:false" json:"mute"`
	Pinned         bool       `gorm:"default:false" json:"pinned"`
	Draft          string     `gorm:"type:varchar(500);default:''" json:"draft"`
	JoinedAt       time.Time  `json:"joinedAt"`
	LeftAt         *time.Time `json:"leftAt"`
}

func (ConversationMember) TableName() string { return "conversation_members" }

// Message 消息。client_msg_id 保证弱网重发幂等，seq 保证会话内有序。
type Message struct {
	Base
	ConversationID uint64  `gorm:"index:idx_conv_seq,priority:1;index:idx_conv_created,priority:1" json:"conversationId"`
	SenderID       uint64  `json:"senderId"`
	ClientMsgID    string  `gorm:"type:varchar(64);uniqueIndex:uk_conv_client_msg,priority:2" json:"clientMsgId"`
	Seq            uint64  `gorm:"index:idx_conv_seq,priority:2" json:"seq"`
	MsgType        int8    `gorm:"type:tinyint" json:"msgType"`
	Content        string  `gorm:"type:text" json:"content"`
	Extra          string  `gorm:"type:json" json:"extra"`
	ReplyTo        *uint64 `json:"replyTo"`
	Status         int8    `gorm:"type:tinyint;default:1" json:"status"`
}

func (Message) TableName() string { return "messages" }

// File 本地文件（内容寻址 + 引用计数）。
type File struct {
	Base
	Hash      string `gorm:"type:varchar(64);uniqueIndex:uk_hash" json:"hash"`
	Path      string `gorm:"type:varchar(255)" json:"path"`
	ThumbPath string `gorm:"type:varchar(255)" json:"thumbPath"`
	Size      int64  `json:"size"`
	Mime      string `gorm:"type:varchar(64)" json:"mime"`
	Kind      int8   `gorm:"type:tinyint" json:"kind"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Duration  int    `json:"duration"`
	RefCount  int    `gorm:"default:0" json:"refCount"`
}

func (File) TableName() string { return "files" }

// MessageDeletion 仅对自己不可见的消息删除记录。
type MessageDeletion struct {
	Base
	MessageID uint64 `gorm:"uniqueIndex:uk_msg_user,priority:1" json:"messageId"`
	UserID    uint64 `gorm:"uniqueIndex:uk_msg_user,priority:2" json:"userId"`
}

func (MessageDeletion) TableName() string { return "message_deletions" }
