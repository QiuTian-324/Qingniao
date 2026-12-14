package dto

import "time"

// MomentUser 动态里的用户摘要（对外一律 UID）。
type MomentUser struct {
	UID      string `json:"uid"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// MomentMedia 动态图片。
type MomentMedia struct {
	Hash     string `json:"hash"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumbUrl"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Size     int64  `json:"size"`
	Mime     string `json:"mime"`
}

// MomentCommentItem 评论响应体。
type MomentCommentItem struct {
	ID          uint64      `json:"id"`
	User        MomentUser  `json:"user"`
	Content     string      `json:"content"`
	ReplyTo     *uint64     `json:"replyTo"`
	ReplyToUser *MomentUser `json:"replyToUser,omitempty"`
	Mine        bool        `json:"mine"`
	CreatedAt   time.Time   `json:"createdAt"`
}

// MomentItem 朋友圈动态响应体。
type MomentItem struct {
	ID           uint64              `json:"id"`
	Author       MomentUser          `json:"author"`
	Content      string              `json:"content"`
	Media        []MomentMedia       `json:"media"`
	Visibility   int8                `json:"visibility"`
	VisibleUsers []string            `json:"visibleUsers"`
	LikeCount    int                 `json:"likeCount"`
	Liked        bool                `json:"liked"`
	LikeUsers    []MomentUser        `json:"likeUsers"`
	CommentCount int                 `json:"commentCount"`
	Comments     []MomentCommentItem `json:"comments"`
	Mine         bool                `json:"mine"`
	CreatedAt    time.Time           `json:"createdAt"`
}

// MomentListResp 朋友圈分页响应。
type MomentListResp struct {
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
	List     []MomentItem `json:"list"`
}

// MomentQuery 动态列表查询：uid 为空表示好友动态流。
type MomentQuery struct {
	PageQuery
	UID string `form:"uid" binding:"omitempty,max=32"`
}

type CreateMomentReq struct {
	Content      string   `json:"content" binding:"max=2000"`
	MediaHashes  []string `json:"mediaHashes" binding:"max=9"`
	Visibility   int8     `json:"visibility" binding:"omitempty,oneof=0 1 2 3"`
	VisibleUsers []string `json:"visibleUsers" binding:"max=200"`
}

type CreateCommentReq struct {
	Content string  `json:"content" binding:"required,max=500"`
	ReplyTo *uint64 `json:"replyTo"`
}

// MomentLikeResp 点赞/取消点赞后的最新状态。
type MomentLikeResp struct {
	MomentID  uint64       `json:"momentId"`
	Liked     bool         `json:"liked"`
	LikeCount int          `json:"likeCount"`
	LikeUsers []MomentUser `json:"likeUsers"`
}
