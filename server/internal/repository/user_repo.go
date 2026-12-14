package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"im/server/internal/model"
)

var ErrRecordNotFound = gorm.ErrRecordNotFound

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) WithTx(tx *gorm.DB) *UserRepo { return &UserRepo{db: tx} }

func (r *UserRepo) Create(ctx context.Context, u *model.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *UserRepo) FindByID(ctx context.Context, id uint64) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByUID(ctx context.Context, uid string) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(ctx).Where("uid = ?", uid).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByAccount 支持用户名 / 邮箱 / 手机号登录。
func (r *UserRepo) FindByAccount(ctx context.Context, account string) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).
		Where("username = ? OR email = ? OR phone = ?", account, account, account).
		First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) ExistsUsername(ctx context.Context, username string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.User{}).Where("username = ?", username).Count(&n).Error
	return n > 0, err
}

func (r *UserRepo) ExistsEmail(ctx context.Context, email string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.User{}).Where("email = ?", email).Count(&n).Error
	return n > 0, err
}

// Search 只做「精确 + 前缀」匹配，避免 %kw% 全表扫描。
// 命中规则：username 精确 / uid 精确 / nickname 前缀。
func (r *UserRepo) Search(ctx context.Context, keyword string, excludeID uint64, limit int) ([]model.User, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []model.User{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	var list []model.User
	err := r.db.WithContext(ctx).
		Where("id <> ?", excludeID).
		Where("username = ? OR uid = ? OR nickname LIKE ?", kw, strings.ToLower(kw), kw+"%").
		Order("id ASC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *UserRepo) FindByIDs(ctx context.Context, ids []uint64) ([]model.User, error) {
	if len(ids) == 0 {
		return []model.User{}, nil
	}
	var list []model.User
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&list).Error
	return list, err
}

func (r *UserRepo) UpdateFields(ctx context.Context, id uint64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Updates(fields).Error
}

func (r *UserRepo) TouchLastLogin(ctx context.Context, id uint64) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Update("last_login_at", now).Error
}

func (r *UserRepo) IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
