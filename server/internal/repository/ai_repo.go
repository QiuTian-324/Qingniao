package repository

import (
	"context"

	"gorm.io/gorm"

	"im/server/internal/model"
)

// AIRepo AI 助手会话与消息仓储。
type AIRepo struct {
	db *gorm.DB
}

func NewAIRepo(db *gorm.DB) *AIRepo { return &AIRepo{db: db} }

func (r *AIRepo) CreateConversation(ctx context.Context, c *model.AIConversation) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *AIRepo) GetConversation(ctx context.Context, userID, id uint64) (*model.AIConversation, error) {
	var c model.AIConversation
	err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *AIRepo) ListConversations(ctx context.Context, userID uint64, limit int) ([]model.AIConversation, error) {
	var list []model.AIConversation
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("last_message_at DESC, id DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *AIRepo) UpdateConversation(ctx context.Context, id uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.AIConversation{}).Where("id = ?", id).Updates(fields).Error
}

func (r *AIRepo) DeleteConversation(ctx context.Context, userID, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("conversation_id = ?", id).Delete(&model.AIMessage{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND user_id = ?", id, userID).Delete(&model.AIConversation{}).Error
	})
}

func (r *AIRepo) CreateMessage(ctx context.Context, m *model.AIMessage) error {
	return r.db.WithContext(ctx).Create(m).Error
}

// ListMessages 返回会话最近 limit 条消息，按时间正序。
func (r *AIRepo) ListMessages(ctx context.Context, convID uint64, limit int) ([]model.AIMessage, error) {
	var list []model.AIMessage
	q := r.db.WithContext(ctx).Where("conversation_id = ?", convID).Order("id DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, nil
}

func (r *AIRepo) UpdateMessage(ctx context.Context, id uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.AIMessage{}).Where("id = ?", id).Updates(fields).Error
}

// DeleteTrailingAssistant 删除会话末尾连续的助手消息（用于「重新生成」）。
// 遇到第一条非助手消息即停止；返回删除条数。
func (r *AIRepo) DeleteTrailingAssistant(ctx context.Context, convID uint64) (int, error) {
	var tail []model.AIMessage
	if err := r.db.WithContext(ctx).
		Where("conversation_id = ?", convID).
		Order("id DESC").Limit(8).
		Find(&tail).Error; err != nil {
		return 0, err
	}
	var ids []uint64
	for _, m := range tail {
		if m.Role != model.AIRoleAssistant {
			break
		}
		ids = append(ids, m.ID)
	}
	if len(ids) == 0 {
		return 0, nil
	}
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Delete(&model.AIMessage{}).Error; err != nil {
		return 0, err
	}
	return len(ids), nil
}
