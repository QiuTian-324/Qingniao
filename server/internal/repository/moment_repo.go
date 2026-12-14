package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"im/server/internal/model"
)

type MomentRepo struct {
	db *gorm.DB
}

func NewMomentRepo(db *gorm.DB) *MomentRepo          { return &MomentRepo{db: db} }
func (r *MomentRepo) WithTx(tx *gorm.DB) *MomentRepo { return &MomentRepo{db: tx} }
func (r *MomentRepo) DB() *gorm.DB                   { return r.db }

// visibilityOf 生成「他人动态对我是否可见」的 SQL 片段：公开 / 部分可见 / 不给谁看。
// visible_users 存的是内部 user_id 数组，故用 JSON_CONTAINS 与数字比较。
func visibilityOf(meID uint64) (string, []any) {
	return `(m.visibility = ?
		OR (m.visibility = ? AND JSON_CONTAINS(m.visible_users, CAST(? AS JSON)))
		OR (m.visibility = ? AND NOT JSON_CONTAINS(m.visible_users, CAST(? AS JSON))))`,
		[]any{model.MomentPublic, model.MomentPartial, meID, model.MomentExcluded, meID}
}

// ListFeed 好友动态流：自己的全部动态 + 好友中被可见性放行的动态。
func (r *MomentRepo) ListFeed(ctx context.Context, meID uint64, friendIDs []uint64, offset, limit int) ([]model.Moment, int64, error) {
	where := "m.author_id = ?"
	args := []any{meID}
	if len(friendIDs) > 0 {
		cond, condArgs := visibilityOf(meID)
		where += " OR (m.author_id IN ? AND " + cond + ")"
		args = append(args, friendIDs)
		args = append(args, condArgs...)
	}
	return r.query(ctx, where, args, offset, limit)
}

// ListByAuthor 某人的动态（用于「我的朋友圈」与查看他人主页）。
func (r *MomentRepo) ListByAuthor(ctx context.Context, meID, authorID uint64, offset, limit int) ([]model.Moment, int64, error) {
	cond, condArgs := visibilityOf(meID)
	where := "m.author_id = ? AND (m.author_id = ? OR " + cond + ")"
	args := []any{authorID, meID}
	args = append(args, condArgs...)
	return r.query(ctx, where, args, offset, limit)
}

func (r *MomentRepo) query(ctx context.Context, where string, args []any, offset, limit int) ([]model.Moment, int64, error) {
	db := r.db.WithContext(ctx)
	var total int64
	if err := db.Table("moments m").Where(where, args...).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Moment
	err := db.Table("moments m").Where(where, args...).
		Order("m.created_at DESC, m.id DESC").Offset(offset).Limit(limit).
		Find(&list).Error
	return list, total, err
}

func (r *MomentRepo) Create(ctx context.Context, m *model.Moment) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *MomentRepo) Get(ctx context.Context, id uint64) (*model.Moment, error) {
	var m model.Moment
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// Delete 连带删除点赞与评论，避免留下孤儿行。
func (r *MomentRepo) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("moment_id = ?", id).Delete(&model.MomentLike{}).Error; err != nil {
			return err
		}
		if err := tx.Where("moment_id = ?", id).Delete(&model.MomentComment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Moment{}, id).Error
	})
}

// Like 点赞，返回是否为本次新增（重复点赞不重复计数）。
func (r *MomentRepo) Like(ctx context.Context, momentID, userID uint64) (bool, error) {
	created := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&model.MomentLike{MomentID: momentID, UserID: userID})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		created = true
		return tx.Model(&model.Moment{}).Where("id = ?", momentID).
			UpdateColumn("like_count", gorm.Expr("like_count + 1")).Error
	})
	return created, err
}

// Unlike 取消点赞，返回是否真的取消了一条记录。
func (r *MomentRepo) Unlike(ctx context.Context, momentID, userID uint64) (bool, error) {
	removed := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Where("moment_id = ? AND user_id = ?", momentID, userID).Delete(&model.MomentLike{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		removed = true
		return tx.Model(&model.Moment{}).Where("id = ? AND like_count > 0", momentID).
			UpdateColumn("like_count", gorm.Expr("like_count - 1")).Error
	})
	return removed, err
}

// ListLikesByMomentIDs 批量取点赞，避免列表 N+1 查询。
func (r *MomentRepo) ListLikesByMomentIDs(ctx context.Context, ids []uint64) ([]model.MomentLike, error) {
	if len(ids) == 0 {
		return []model.MomentLike{}, nil
	}
	var list []model.MomentLike
	err := r.db.WithContext(ctx).Where("moment_id IN ?", ids).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *MomentRepo) CreateComment(ctx context.Context, c *model.MomentComment) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(c).Error; err != nil {
			return err
		}
		return tx.Model(&model.Moment{}).Where("id = ?", c.MomentID).
			UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error
	})
}

func (r *MomentRepo) GetComment(ctx context.Context, id uint64) (*model.MomentComment, error) {
	var c model.MomentComment
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *MomentRepo) DeleteComment(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var c model.MomentComment
		if err := tx.First(&c, id).Error; err != nil {
			return err
		}
		if err := tx.Delete(&model.MomentComment{}, id).Error; err != nil {
			return err
		}
		return tx.Model(&model.Moment{}).Where("id = ? AND comment_count > 0", c.MomentID).
			UpdateColumn("comment_count", gorm.Expr("comment_count - 1")).Error
	})
}

// ListCommentsByMomentIDs 批量取评论，按时间正序，前端可直接渲染。
func (r *MomentRepo) ListCommentsByMomentIDs(ctx context.Context, ids []uint64) ([]model.MomentComment, error) {
	if len(ids) == 0 {
		return []model.MomentComment{}, nil
	}
	var list []model.MomentComment
	err := r.db.WithContext(ctx).Where("moment_id IN ?", ids).Order("id ASC").Find(&list).Error
	return list, err
}

// GetFilesByHashes 批量取动态图片的元信息（尺寸、缩略图路径等）。
func (r *MomentRepo) GetFilesByHashes(ctx context.Context, hashes []string) ([]model.File, error) {
	if len(hashes) == 0 {
		return []model.File{}, nil
	}
	var list []model.File
	err := r.db.WithContext(ctx).Where("hash IN ?", hashes).Find(&list).Error
	return list, err
}
