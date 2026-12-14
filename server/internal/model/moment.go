package model

// 朋友圈可见范围：0 公开（好友可见） 1 私密（仅自己） 2 部分可见 3 不给谁看
const (
	MomentPublic   int8 = 0
	MomentPrivate  int8 = 1
	MomentPartial  int8 = 2
	MomentExcluded int8 = 3
)

// Moment 朋友圈动态。media 与 visible_users 存 JSON 字符串（MySQL JSON 列不接受空串）。
type Moment struct {
	Base
	AuthorID     uint64 `gorm:"index:idx_moment_author" json:"authorId"`
	Content      string `gorm:"type:text" json:"content"`
	Media        string `gorm:"type:json" json:"media"`
	Visibility   int8   `gorm:"type:tinyint;default:0;index:idx_moment_visibility" json:"visibility"`
	VisibleUsers string `gorm:"type:json" json:"visibleUsers"`
	LikeCount    int    `gorm:"default:0" json:"likeCount"`
	CommentCount int    `gorm:"default:0" json:"commentCount"`
}

func (Moment) TableName() string { return "moments" }

// MomentLike 点赞，唯一键保证同一人只点一次。
type MomentLike struct {
	Base
	MomentID uint64 `gorm:"uniqueIndex:uk_moment_like_user,priority:1" json:"momentId"`
	UserID   uint64 `gorm:"uniqueIndex:uk_moment_like_user,priority:2" json:"userId"`
}

func (MomentLike) TableName() string { return "moment_likes" }

// MomentComment 评论，reply_to 指向被回复的评论。
type MomentComment struct {
	Base
	MomentID uint64  `gorm:"index:idx_moment_comment" json:"momentId"`
	UserID   uint64  `json:"userId"`
	ReplyTo  *uint64 `json:"replyTo"`
	Content  string  `gorm:"type:varchar(500)" json:"content"`
}

func (MomentComment) TableName() string { return "moment_comments" }
