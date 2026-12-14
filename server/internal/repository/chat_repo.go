package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"im/server/internal/dto"
	"im/server/internal/model"
)

type ChatRepo struct {
	db *gorm.DB
}

func NewChatRepo(db *gorm.DB) *ChatRepo          { return &ChatRepo{db: db} }
func (r *ChatRepo) WithTx(tx *gorm.DB) *ChatRepo { return &ChatRepo{db: tx} }
func (r *ChatRepo) DB() *gorm.DB                 { return r.db }

// ConversationRow 会话列表查询结果（附带当前成员视图字段）。
type ConversationRow struct {
	ID          uint64
	Type        int8
	Name        string
	Avatar      string
	OwnerID     *uint64
	LastMsgID   *uint64
	LastMsgAt   *time.Time
	LastMsgSeq  uint64
	CreatedAt   time.Time
	UnreadCount int
	Pinned      bool
	Mute        bool
	Draft       string
	LastReadSeq uint64
	MemberCount int
}

// FindDirectConversation 复用同一对用户的单聊会话。
func (r *ChatRepo) FindDirectConversation(ctx context.Context, a, b uint64) (*model.Conversation, error) {
	var conv model.Conversation
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.* FROM conversations c
		WHERE c.type = ?
		  AND EXISTS (SELECT 1 FROM conversation_members m WHERE m.conversation_id = c.id AND m.user_id = ? AND m.left_at IS NULL)
		  AND EXISTS (SELECT 1 FROM conversation_members m WHERE m.conversation_id = c.id AND m.user_id = ? AND m.left_at IS NULL)
		ORDER BY c.id LIMIT 1`, model.ConversationDirect, a, b).Scan(&conv).Error
	if err != nil {
		return nil, err
	}
	if conv.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &conv, nil
}

func (r *ChatRepo) GetConversation(ctx context.Context, id uint64) (*model.Conversation, error) {
	var conv model.Conversation
	err := r.db.WithContext(ctx).First(&conv, id).Error
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

// CreateConversationWithMembers 事务内建会话加成员。
func (r *ChatRepo) CreateConversationWithMembers(ctx context.Context, conv *model.Conversation, members []*model.ConversationMember) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(conv).Error; err != nil {
			return err
		}
		for _, m := range members {
			m.ConversationID = conv.ID
			if m.JoinedAt.IsZero() {
				m.JoinedAt = time.Now()
			}
		}
		return tx.Create(members).Error
	})
}

func (r *ChatRepo) GetMember(ctx context.Context, convID, userID uint64) (*model.ConversationMember, error) {
	var m model.ConversationMember
	err := r.db.WithContext(ctx).
		Where("conversation_id = ? AND user_id = ? AND left_at IS NULL", convID, userID).
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *ChatRepo) ListMembers(ctx context.Context, convID uint64) ([]model.ConversationMember, error) {
	var list []model.ConversationMember
	err := r.db.WithContext(ctx).Where("conversation_id = ? AND left_at IS NULL", convID).
		Order("role DESC, id ASC").Find(&list).Error
	return list, err
}

func (r *ChatRepo) ListMemberUserIDs(ctx context.Context, convID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&model.ConversationMember{}).
		Where("conversation_id = ? AND left_at IS NULL", convID).
		Pluck("user_id", &ids).Error
	return ids, err
}

func (r *ChatRepo) CountMembers(ctx context.Context, convID uint64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.ConversationMember{}).
		Where("conversation_id = ? AND left_at IS NULL", convID).Count(&n).Error
	return n, err
}

func (r *ChatRepo) ListConversations(ctx context.Context, userID uint64) ([]ConversationRow, error) {
	var rows []ConversationRow
	err := r.db.WithContext(ctx).Table("conversations c").
		Select(`c.id, c.type, c.name, c.avatar, c.owner_id, c.last_msg_id, c.last_msg_at,
			c.last_msg_seq, c.created_at, m.unread_count, m.pinned, m.mute, m.draft, m.last_read_seq,
			(SELECT COUNT(*) FROM conversation_members x WHERE x.conversation_id = c.id AND x.left_at IS NULL) AS member_count`).
		Joins("JOIN conversation_members m ON m.conversation_id = c.id AND m.user_id = ? AND m.left_at IS NULL", userID).
		Order("m.pinned DESC, c.last_msg_at DESC, c.id DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *ChatRepo) UpdateConversationFields(ctx context.Context, id uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.Conversation{}).Where("id = ?", id).Updates(fields).Error
}

func (r *ChatRepo) UpdateMemberFields(ctx context.Context, convID, userID uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.ConversationMember{}).
		Where("conversation_id = ? AND user_id = ?", convID, userID).Updates(fields).Error
}

func (r *ChatRepo) AddMembers(ctx context.Context, convID uint64, members []*model.ConversationMember) error {
	for _, m := range members {
		m.ConversationID = convID
		if m.JoinedAt.IsZero() {
			m.JoinedAt = time.Now()
		}
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "conversation_id"}, {Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]any{"left_at": nil}),
	}).Create(members).Error
}

func (r *ChatRepo) RemoveMember(ctx context.Context, convID, userID uint64) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&model.ConversationMember{}).
		Where("conversation_id = ? AND user_id = ? AND left_at IS NULL", convID, userID).
		Updates(map[string]any{"left_at": now, "role": model.MemberRoleNormal}).Error
}

// SendMessage 在同一事务内分配 seq、落消息、累加其他成员未读。
// 命中 client_msg_id 时直接返回原消息，保证幂等。
func (r *ChatRepo) SendMessage(ctx context.Context, msg *model.Message) (*model.Message, bool, error) {
	var result *model.Message
	created := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.Message
		err := tx.Where("conversation_id = ? AND client_msg_id = ?", msg.ConversationID, msg.ClientMsgID).
			First(&existing).Error
		if err == nil {
			result = &existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		var conv model.Conversation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&conv, msg.ConversationID).Error; err != nil {
			return err
		}
		conv.LastMsgSeq++
		msg.Seq = conv.LastMsgSeq
		if err := tx.Create(msg).Error; err != nil {
			// 并发下另一请求先插入：按唯一键回读原消息
			if tx.Where("conversation_id = ? AND client_msg_id = ?", msg.ConversationID, msg.ClientMsgID).
				First(&existing).Error == nil {
				result = &existing
				return nil
			}
			return err
		}
		now := time.Now()
		if err := tx.Model(&model.Conversation{}).Where("id = ?", conv.ID).
			Updates(map[string]any{
				"last_msg_seq": conv.LastMsgSeq,
				"last_msg_id":  msg.ID,
				"last_msg_at":  now,
			}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.ConversationMember{}).
			Where("conversation_id = ? AND user_id <> ? AND left_at IS NULL", msg.ConversationID, msg.SenderID).
			UpdateColumn("unread_count", gorm.Expr("unread_count + 1")).Error; err != nil {
			return err
		}
		result = msg
		created = true
		return nil
	})
	return result, created, err
}

func (r *ChatRepo) GetMessage(ctx context.Context, id uint64) (*model.Message, error) {
	var m model.Message
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// GetMessagesByIDs 批量取消息，用于渲染引用回复的摘要（一次查询，避免 N+1）。
func (r *ChatRepo) GetMessagesByIDs(ctx context.Context, ids []uint64) ([]model.Message, error) {
	if len(ids) == 0 {
		return []model.Message{}, nil
	}
	var list []model.Message
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&list).Error
	return list, err
}

// ListMessages 支持 afterSeq 增量拉取与 beforeId 向上翻页，结果按 seq 升序。
func (r *ChatRepo) ListMessages(ctx context.Context, convID, userID uint64, q dto.MessageQuery) ([]model.Message, error) {
	tx := r.db.WithContext(ctx).Model(&model.Message{}).
		Where("conversation_id = ? AND status <> ?", convID, model.MsgStatusRecalled).
		Where("id NOT IN (SELECT message_id FROM message_deletions WHERE user_id = ?)", userID)
	if q.AfterSeq > 0 {
		tx = tx.Where("seq > ?", q.AfterSeq).Order("seq ASC")
	} else if q.BeforeID > 0 {
		tx = tx.Where("id < ?", q.BeforeID).Order("seq DESC")
	} else {
		tx = tx.Order("seq DESC")
	}
	var list []model.Message
	if err := tx.Limit(q.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}
	// 统一按时间正序返回，前端直接追加/前置
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, nil
}

func (r *ChatRepo) SearchMessages(ctx context.Context, convID, userID uint64, keyword string, offset, limit int) ([]model.Message, int64, error) {
	base := r.db.WithContext(ctx).Model(&model.Message{}).
		Where("conversation_id = ? AND status <> ?", convID, model.MsgStatusRecalled).
		Where("id NOT IN (SELECT message_id FROM message_deletions WHERE user_id = ?)", userID).
		Where("content LIKE ?", "%"+keyword+"%")
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Message
	if err := base.Order("seq DESC").Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *ChatRepo) RecallMessage(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Model(&model.Message{}).
		Where("id = ?", id).Update("status", model.MsgStatusRecalled).Error
}

func (r *ChatRepo) DeleteMessageForUser(ctx context.Context, msgID, userID uint64) error {
	d := &model.MessageDeletion{MessageID: msgID, UserID: userID}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(d).Error
}

// MarkRead 更新已读游标并清零未读。
func (r *ChatRepo) MarkRead(ctx context.Context, convID, userID, seq uint64) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE conversation_members
		SET unread_count = 0,
		    last_read_seq = GREATEST(last_read_seq, ?),
		    last_read_msg_id = COALESCE((SELECT id FROM messages WHERE conversation_id = ? AND seq <= ? ORDER BY seq DESC LIMIT 1), last_read_msg_id)
		WHERE conversation_id = ? AND user_id = ?`, seq, convID, seq, convID, userID).Error
}

// ---- 文件 ----

func (r *ChatRepo) GetFileByHash(ctx context.Context, hash string) (*model.File, error) {
	var f model.File
	if err := r.db.WithContext(ctx).Where("hash = ?", hash).First(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *ChatRepo) CreateFile(ctx context.Context, f *model.File) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *ChatRepo) IncrFileRef(ctx context.Context, hash string) error {
	return r.db.WithContext(ctx).Model(&model.File{}).
		Where("hash = ?", hash).UpdateColumn("ref_count", gorm.Expr("ref_count + 1")).Error
}

func (r *ChatRepo) DecrFileRef(ctx context.Context, hash string) error {
	return r.db.WithContext(ctx).Model(&model.File{}).
		Where("hash = ? AND ref_count > 0", hash).UpdateColumn("ref_count", gorm.Expr("ref_count - 1")).Error
}

// ListOrphanFiles 找出引用为 0 且创建时间较早的文件，供定时清理。
func (r *ChatRepo) ListOrphanFiles(ctx context.Context, before time.Time, limit int) ([]model.File, error) {
	var list []model.File
	err := r.db.WithContext(ctx).
		Where("ref_count = 0 AND created_at < ?", before).
		Limit(limit).Find(&list).Error
	return list, err
}

func (r *ChatRepo) DeleteFile(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.File{}, id).Error
}
