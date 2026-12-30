package model

import "time"

// AI 消息角色
const (
	AIRoleUser      = "user"
	AIRoleAssistant = "assistant"
)

// AI 消息形态：文本对话 / 图片生成结果
const (
	AIKindText  = "text"
	AIKindImage = "image"
)

// AI 消息状态：完整 / 被中断的残片 / 失败
const (
	AIStatusOK      = "ok"
	AIStatusPartial = "partial"
	AIStatusError   = "error"
)

// AIConversation AI 助手会话。按用户隔离，标题取首条提问的前若干字。
type AIConversation struct {
	Base
	SoftDelete
	UserID        uint64    `gorm:"index:idx_ai_conv_user" json:"userId"`
	Title         string    `gorm:"type:varchar(120)" json:"title"`
	Model         string    `gorm:"type:varchar(80)" json:"model"`
	LastMessageAt time.Time `json:"lastMessageAt"`
}

func (AIConversation) TableName() string { return "ai_conversations" }

// AIMessage 单条 AI 对话消息。Images 存 JSON 数组（以文件哈希引用本地文件存储），
// content/reasoning 用 longtext，思维链与正文分开保存便于折叠展示。
type AIMessage struct {
	Base
	ConversationID   uint64 `gorm:"index:idx_ai_msg_conv" json:"conversationId"`
	UserID           uint64 `json:"userId"`
	Role             string `gorm:"type:varchar(16)" json:"role"`
	Kind             string `gorm:"type:varchar(16)" json:"kind"`
	Content          string `gorm:"type:longtext" json:"content"`
	Reasoning        string `gorm:"type:longtext" json:"reasoning"`
	Model            string `gorm:"type:varchar(80)" json:"model"`
	Images           string `gorm:"type:json" json:"images"`
	Status           string `gorm:"type:varchar(16)" json:"status"`
	PromptTokens     int    `json:"promptTokens"`
	CompletionTokens int    `json:"completionTokens"`
}

func (AIMessage) TableName() string { return "ai_messages" }
