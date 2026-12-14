package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"im/server/internal/model"
)

type FriendRepo struct {
	db *gorm.DB
}

func NewFriendRepo(db *gorm.DB) *FriendRepo { return &FriendRepo{db: db} }

func (r *FriendRepo) WithTx(tx *gorm.DB) *FriendRepo { return &FriendRepo{db: tx} }

func (r *FriendRepo) DB() *gorm.DB { return r.db }

// ---- 好友关系 ----

func (r *FriendRepo) ListByUser(ctx context.Context, userID uint64) ([]model.Friendship, error) {
	var list []model.Friendship
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status <> ?", userID, model.FriendStatusBlocked).
		Order("is_star DESC, created_at ASC").
		Find(&list).Error
	return list, err
}

func (r *FriendRepo) Get(ctx context.Context, userID, friendID uint64) (*model.Friendship, error) {
	var f model.Friendship
	err := r.db.WithContext(ctx).Where("user_id = ? AND friend_id = ?", userID, friendID).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FriendRepo) AreFriends(ctx context.Context, a, b uint64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Friendship{}).
		Where("user_id = ? AND friend_id = ? AND status <> ?", a, b, model.FriendStatusBlocked).
		Count(&n).Error
	return n > 0, err
}

// Upsert 写入好友关系：若唯一键冲突（如重新加回）则恢复并覆盖备注。
func (r *FriendRepo) Upsert(ctx context.Context, f *model.Friendship) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "friend_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"remark":     f.Remark,
			"group_name": f.GroupName,
			"is_star":    f.IsStar,
			"status":     model.FriendStatusNormal,
			"deleted_at": nil,
			"updated_at": time.Now(),
		}),
	}).Create(f).Error
}

func (r *FriendRepo) UpdateFields(ctx context.Context, userID, friendID uint64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&model.Friendship{}).
		Where("user_id = ? AND friend_id = ?", userID, friendID).
		Updates(fields).Error
}

// DeletePair 双向删除（软删），保留历史便于追溯。
func (r *FriendRepo) DeletePair(ctx context.Context, a, b uint64) error {
	return r.db.WithContext(ctx).
		Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)", a, b, b, a).
		Delete(&model.Friendship{}).Error
}

// ---- 好友申请 ----

func (r *FriendRepo) CreateRequest(ctx context.Context, req *model.FriendRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *FriendRepo) GetRequest(ctx context.Context, id uint64) (*model.FriendRequest, error) {
	var req model.FriendRequest
	if err := r.db.WithContext(ctx).First(&req, id).Error; err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *FriendRepo) GetPending(ctx context.Context, from, to uint64) (*model.FriendRequest, error) {
	var req model.FriendRequest
	err := r.db.WithContext(ctx).
		Where("from_user_id = ? AND to_user_id = ? AND status = ?", from, to, model.RequestPending).
		Order("id DESC").First(&req).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

// ListRequests direction: received / sent；status 为空表示全部。
func (r *FriendRepo) ListRequests(ctx context.Context, userID uint64, direction, status string, offset, limit int) ([]model.FriendRequest, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.FriendRequest{})
	if direction == "sent" {
		q = q.Where("from_user_id = ?", userID)
	} else {
		q = q.Where("to_user_id = ?", userID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []model.FriendRequest
	if err := q.Order("created_at DESC, id DESC").Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *FriendRepo) CountPendingByTo(ctx context.Context, to uint64) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.FriendRequest{}).
		Where("to_user_id = ? AND status = ?", to, model.RequestPending).Count(&n).Error
	return n, err
}

func (r *FriendRepo) UpdateRequest(ctx context.Context, id uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.FriendRequest{}).Where("id = ?", id).Updates(fields).Error
}

// ExpireStale 把 before 之前仍待处理的申请置为过期，返回按接收人分组的受影响条数，
// 便于调用方同步扣减未读缓存。
func (r *FriendRepo) ExpireStale(ctx context.Context, before time.Time) (map[uint64]int64, error) {
	var rows []model.FriendRequest
	if err := r.db.WithContext(ctx).
		Select("to_user_id").
		Where("status = ? AND created_at < ?", model.RequestPending, before).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return map[uint64]int64{}, nil
	}

	affected := make(map[uint64]int64, len(rows))
	for i := range rows {
		affected[rows[i].ToUserID]++
	}
	now := time.Now()
	if err := r.db.WithContext(ctx).
		Model(&model.FriendRequest{}).
		Where("status = ? AND created_at < ?", model.RequestPending, before).
		Updates(map[string]any{
			"status":     model.RequestExpired,
			"handled_at": now,
		}).Error; err != nil {
		return nil, err
	}
	return affected, nil
}

// CloseOtherPending 把两人之间其余待处理申请一并关闭，避免脏数据。
func (r *FriendRepo) CloseOtherPending(ctx context.Context, a, b uint64, status int8) error {
	return r.db.WithContext(ctx).Model(&model.FriendRequest{}).
		Where("status = ?", model.RequestPending).
		Where("(from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?)", a, b, b, a).
		Updates(map[string]any{"status": status, "handled_at": time.Now()}).Error
}

// ListByFriendIDs 批量取「我 → 这批人」的好友关系，用于搜索结果的关系判定。
func (r *FriendRepo) ListByFriendIDs(ctx context.Context, userID uint64, ids []uint64) ([]model.Friendship, error) {
	if len(ids) == 0 {
		return []model.Friendship{}, nil
	}
	var list []model.Friendship
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND friend_id IN ? AND status <> ?", userID, ids, model.FriendStatusBlocked).
		Find(&list).Error
	return list, err
}

// ListBlockedFriendIDs 批量取「我 → 这批人」中被我拉黑的好友 id。
func (r *FriendRepo) ListBlockedFriendIDs(ctx context.Context, userID uint64, ids []uint64) ([]uint64, error) {
	if len(ids) == 0 {
		return []uint64{}, nil
	}
	var blocked []uint64
	err := r.db.WithContext(ctx).
		Model(&model.Friendship{}).
		Where("user_id = ? AND friend_id IN ? AND status = ?", userID, ids, model.FriendStatusBlocked).
		Pluck("friend_id", &blocked).Error
	return blocked, err
}

// IsBlocked 判断 userID 是否已拉黑 targetID（仅看 userID 这一侧的关系行）。
func (r *FriendRepo) IsBlocked(ctx context.Context, userID, targetID uint64) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Friendship{}).
		Where("user_id = ? AND friend_id = ? AND status = ?", userID, targetID, model.FriendStatusBlocked).
		Count(&n).Error
	return n > 0, err
}

// IsBlockedBy 判断 targetID 是否拉黑了 userID（看对方那一侧的关系行）。
func (r *FriendRepo) IsBlockedBy(ctx context.Context, userID, targetID uint64) (bool, error) {
	return r.IsBlocked(ctx, targetID, userID)
}

// ---- 好友分组 ----

func (r *FriendRepo) ListGroups(ctx context.Context, userID uint64) ([]model.FriendGroup, error) {
	var list []model.FriendGroup
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("sort ASC, id ASC").
		Find(&list).Error
	return list, err
}

func (r *FriendRepo) GetGroup(ctx context.Context, userID uint64, name string) (*model.FriendGroup, error) {
	var g model.FriendGroup
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND name = ?", userID, name).First(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *FriendRepo) CreateGroup(ctx context.Context, g *model.FriendGroup) error {
	return r.db.WithContext(ctx).Create(g).Error
}

func (r *FriendRepo) RenameGroup(ctx context.Context, userID uint64, oldName, newName string) error {
	return r.db.WithContext(ctx).
		Model(&model.FriendGroup{}).
		Where("user_id = ? AND name = ?", userID, oldName).
		Update("name", newName).Error
}

func (r *FriendRepo) DeleteGroup(ctx context.Context, userID uint64, name string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND name = ?", userID, name).
		Delete(&model.FriendGroup{}).Error
}

// CountGroupMembers 统计某分组下的好友数（未软删且未拉黑）。
func (r *FriendRepo) CountGroupMembers(ctx context.Context, userID uint64, group string) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Friendship{}).
		Where("user_id = ? AND group_name = ? AND status <> ?", userID, group, model.FriendStatusBlocked).
		Count(&n).Error
	return n, err
}

// UpsertBlocked 写入或更新一条拉黑关系（status=2）。
func (r *FriendRepo) UpsertBlocked(ctx context.Context, f *model.Friendship) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "friend_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"status":     model.FriendStatusBlocked,
			"deleted_at": nil,
			"updated_at": time.Now(),
		}),
	}).Create(f).Error
}

// ListBlocked 列出我被拉黑的人（status=2 的关系行）。
func (r *FriendRepo) ListBlocked(ctx context.Context, userID uint64) ([]model.Friendship, error) {
	var list []model.Friendship
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, model.FriendStatusBlocked).
		Order("updated_at DESC").
		Find(&list).Error
	return list, err
}

// DeleteRelation 删除单向关系行（软删）。
func (r *FriendRepo) DeleteRelation(ctx context.Context, userID, friendID uint64) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND friend_id = ?", userID, friendID).
		Delete(&model.Friendship{}).Error
}

// RemoveBlocked 解除拉黑：物理删除「我 → 对方」这一行拉黑记录。
func (r *FriendRepo) RemoveBlocked(ctx context.Context, userID, friendID uint64) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND friend_id = ?", userID, friendID).
		Delete(&model.Friendship{}).Error
}

// MoveGroup 重命名好友关系里的分组名（事务内调用）。
func (r *FriendRepo) MoveGroup(ctx context.Context, userID uint64, from, to string) error {
	return r.db.WithContext(ctx).Model(&model.Friendship{}).
		Where("user_id = ? AND group_name = ?", userID, from).
		Update("group_name", to).Error
}

// SetFriendGroup 修改单个好友的分组（事务内调用）。
func (r *FriendRepo) SetFriendGroup(ctx context.Context, userID, friendID uint64, group string) error {
	return r.db.WithContext(ctx).Model(&model.Friendship{}).
		Where("user_id = ? AND friend_id = ?", userID, friendID).
		Update("group_name", group).Error
}

// ListPendingBetween 批量取「我与这批人之间」待处理的申请（双向）。
func (r *FriendRepo) ListPendingBetween(ctx context.Context, meID uint64, ids []uint64) ([]model.FriendRequest, error) {
	if len(ids) == 0 {
		return []model.FriendRequest{}, nil
	}
	var list []model.FriendRequest
	err := r.db.WithContext(ctx).
		Where("status = ?", model.RequestPending).
		Where("(from_user_id = ? AND to_user_id IN ?) OR (to_user_id = ? AND from_user_id IN ?)",
			meID, ids, meID, ids).
		Find(&list).Error
	return list, err
}
