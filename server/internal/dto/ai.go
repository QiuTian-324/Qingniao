package dto

import "time"

// AIModelItem 模型选择器里的一个模型。
type AIModelItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`     // 原始短名，如 doubao-seed-2-1-lite
	Label    string `json:"label"`    // 展示名，如 Doubao Seed 2.1 Lite
	Category string `json:"category"` // chat / image / video / 3d / other
	Vision   bool   `json:"vision"`   // 是否支持图片输入
	Thinking bool   `json:"thinking"` // 是否支持深度思考开关
	Default  bool   `json:"default"`  // 是否默认模型
}

// AIModelListResp 模型列表响应。
type AIModelListResp struct {
	DefaultChatModel  string        `json:"defaultChatModel"`
	DefaultImageModel string        `json:"defaultImageModel"`
	Models            []AIModelItem `json:"models"`
}

// AIConversationItem 会话列表项。
type AIConversationItem struct {
	ID            uint64    `json:"id"`
	Title         string    `json:"title"`
	Model         string    `json:"model"`
	LastMessageAt time.Time `json:"lastMessageAt"`
	CreatedAt     time.Time `json:"createdAt"`
}

// AIConversationListResp 会话列表响应。
type AIConversationListResp struct {
	List []AIConversationItem `json:"list"`
}

// AIImageItem 消息中的图片（用户上传的图或 AI 生成的图），统一以哈希引用本地文件。
type AIImageItem struct {
	Hash     string `json:"hash"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumbUrl,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

// AIMessageItem 单条消息响应体。
type AIMessageItem struct {
	ID             uint64        `json:"id"`
	ConversationID uint64        `json:"conversationId"`
	Role           string        `json:"role"`
	Kind           string        `json:"kind"`
	Content        string        `json:"content"`
	Reasoning      string        `json:"reasoning,omitempty"`
	Model          string        `json:"model"`
	Images         []AIImageItem `json:"images"`
	Status         string        `json:"status"`
	CreatedAt      time.Time     `json:"createdAt"`
}

// AIConversationDetail 会话详情（含全部消息）。
type AIConversationDetail struct {
	Conversation AIConversationItem `json:"conversation"`
	Messages     []AIMessageItem    `json:"messages"`
}

// CreateAIChatReq 发送消息 / 重新生成。ConversationID 为空表示新建会话。
type CreateAIChatReq struct {
	ConversationID uint64   `json:"conversationId"`
	Content        string   `json:"content" binding:"max=8000"`
	Model          string   `json:"model" binding:"max=80"`
	Thinking       *bool    `json:"thinking"`
	ImageHashes    []string `json:"imageHashes" binding:"max=4"`
	Regenerate     bool     `json:"regenerate"`
}

// GenerateAIImageReq 文生图请求。
type GenerateAIImageReq struct {
	ConversationID uint64 `json:"conversationId"`
	Prompt         string `json:"prompt" binding:"required,max=1000"`
	Model          string `json:"model" binding:"max=80"`
	Size           string `json:"size" binding:"max=16"`
}

// GenerateAIImageResp 文生图结果（含落库后的用户消息与助手消息）。
type GenerateAIImageResp struct {
	ConversationID   uint64         `json:"conversationId"`
	Title            string         `json:"title"`
	Model            string         `json:"model"`
	UserMessage      *AIMessageItem `json:"userMessage"`
	AssistantMessage *AIMessageItem `json:"assistantMessage"`
}

// UpdateAIConversationReq 修改会话标题或模型。
type UpdateAIConversationReq struct {
	Title *string `json:"title" binding:"omitempty,max=120"`
	Model *string `json:"model" binding:"omitempty,max=80"`
}

// AIUsage token 用量。
type AIUsage struct {
	PromptTokens     int `json:"promptTokens"`
	CompletionTokens int `json:"completionTokens"`
}

// AIChatEvent SSE 事件。type：conversation / user_message / reasoning / content / done / error。
type AIChatEvent struct {
	Type           string         `json:"type"`
	ConversationID uint64         `json:"conversationId,omitempty"`
	Title          string         `json:"title,omitempty"`
	Model          string         `json:"model,omitempty"`
	Delta          string         `json:"delta,omitempty"`
	Message        *AIMessageItem `json:"message,omitempty"`
	Usage          *AIUsage       `json:"usage,omitempty"`
	Error          string         `json:"error,omitempty"`
}
