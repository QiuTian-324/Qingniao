package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"im/server/internal/cache"
	"im/server/internal/dto"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/hash"
	"im/server/internal/repository"
)

// 关系枚举
const (
	RelationNone            = "none"
	RelationFriend          = "friend"
	RelationPendingSent     = "pending_sent"
	RelationPendingReceived = "pending_received"
	RelationSelf            = "self"
	RelationBlocked         = "blocked" // 我把对方拉黑了
)

type UserService struct {
	users   *repository.UserRepo
	friends *repository.FriendRepo
	cache   *cache.Client
	log     *slog.Logger
}

func NewUserService(users *repository.UserRepo, friends *repository.FriendRepo, c *cache.Client, log *slog.Logger) *UserService {
	return &UserService{users: users, friends: friends, cache: c, log: log}
}

func (s *UserService) Me(ctx context.Context, id uint64) (*dto.UserMe, error) {
	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return nil, errcode.ErrUserNotFound
		}
		s.log.Error("get me failed", "err", err)
		return nil, errcode.ErrInternal
	}
	return toUserMe(u), nil
}

func (s *UserService) UpdateProfile(ctx context.Context, id uint64, req *dto.UpdateProfileReq) (*dto.UserMe, error) {
	fields := map[string]any{}

	if req.Nickname != nil {
		n := strings.TrimSpace(*req.Nickname)
		if e := validateNickname(n); e != nil {
			return nil, e
		}
		fields["nickname"] = n
	}
	if req.Avatar != nil {
		a := strings.TrimSpace(*req.Avatar)
		if len(a) > 255 {
			return nil, errcode.ErrParam.WithMsg("头像地址过长")
		}
		fields["avatar"] = a
	}
	if req.Gender != nil {
		if *req.Gender < 0 || *req.Gender > 2 {
			return nil, errcode.ErrParam.WithMsg("性别取值不合法")
		}
		fields["gender"] = *req.Gender
	}
	if req.Signature != nil {
		sig := strings.TrimSpace(*req.Signature)
		if len([]rune(sig)) > 140 {
			return nil, errcode.ErrParam.WithMsg("个性签名最多 140 个字符")
		}
		fields["signature"] = sig
	}
	if req.Region != nil {
		r := strings.TrimSpace(*req.Region)
		if len([]rune(r)) > 64 {
			return nil, errcode.ErrParam.WithMsg("地区最多 64 个字符")
		}
		fields["region"] = r
	}

	if len(fields) == 0 {
		return s.Me(ctx, id)
	}
	if err := s.users.UpdateFields(ctx, id, fields); err != nil {
		s.log.Error("update profile failed", "err", err)
		return nil, errcode.ErrInternal
	}
	return s.Me(ctx, id)
}

func (s *UserService) ChangePassword(ctx context.Context, id uint64, uid string, req *dto.ChangePasswordReq) error {
	if req.NewPassword != req.ConfirmPassword {
		return errcode.ErrParam.WithMsg("两次输入的新密码不一致")
	}
	if e := validatePassword(req.NewPassword); e != nil {
		return e
	}
	if req.NewPassword == req.OldPassword {
		return errcode.ErrSamePassword
	}

	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return errcode.ErrUserNotFound
		}
		s.log.Error("change password find user failed", "err", err)
		return errcode.ErrInternal
	}
	if !hash.Verify(u.PasswordHash, req.OldPassword) {
		return errcode.ErrOldPassword
	}

	newHash, err := hash.Password(req.NewPassword)
	if err != nil {
		s.log.Error("hash new password failed", "err", err)
		return errcode.ErrInternal
	}
	if err := s.users.UpdateFields(ctx, id, map[string]any{"password_hash": newHash}); err != nil {
		s.log.Error("update password failed", "err", err)
		return errcode.ErrInternal
	}
	// 改密后所有会话失效，强制重新登录
	_ = s.cache.RevokeRefresh(ctx, uid)
	s.log.Info("password changed", "uid", uid)
	return nil
}

func (s *UserService) Search(ctx context.Context, meID uint64, keyword string, limit int) (*dto.SearchUsersResp, error) {
	keyword = strings.TrimSpace(keyword)
	if len([]rune(keyword)) < 1 {
		return &dto.SearchUsersResp{List: []dto.UserCard{}}, nil
	}
	if len([]rune(keyword)) > 32 {
		return nil, errcode.ErrParam.WithMsg("搜索关键词过长")
	}

	users, err := s.users.Search(ctx, keyword, meID, limit)
	if err != nil {
		s.log.Error("search users failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if len(users) == 0 {
		return &dto.SearchUsersResp{List: []dto.UserCard{}}, nil
	}

	ids := make([]uint64, 0, len(users))
	for i := range users {
		ids = append(ids, users[i].ID)
	}
	rel, remarks := s.relations(ctx, meID, ids)

	out := make([]dto.UserCard, 0, len(users))
	for i := range users {
		u := &users[i]
		card := dto.UserCard{
			UserBrief: toUserBrief(u),
			Gender:    u.Gender,
			Region:    u.Region,
			Relation:  rel[u.ID],
		}
		if r, ok := remarks[u.ID]; ok {
			card.Remark = r
		}
		out = append(out, card)
	}
	return &dto.SearchUsersResp{List: out}, nil
}

func (s *UserService) Card(ctx context.Context, meID uint64, targetUID string) (*dto.UserCard, error) {
	targetUID = strings.TrimSpace(targetUID)
	if targetUID == "" {
		return nil, errcode.ErrParam.WithMsg("用户标识不能为空")
	}
	u, err := s.users.FindByUID(ctx, targetUID)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return nil, errcode.ErrTargetNotFound
		}
		s.log.Error("get user card failed", "err", err)
		return nil, errcode.ErrInternal
	}

	rel, remarks := s.relations(ctx, meID, []uint64{u.ID})
	card := &dto.UserCard{
		UserBrief: toUserBrief(u),
		Gender:    u.Gender,
		Region:    u.Region,
		Relation:  rel[u.ID],
		Remark:    remarks[u.ID],
	}
	if card.Remark == "" {
		card.Remark = u.Nickname
	}
	return card, nil
}

// relations 批量计算「我与这批用户」的关系，3 次查询代替 N+1。
func (s *UserService) relations(ctx context.Context, meID uint64, ids []uint64) (map[uint64]string, map[uint64]string) {
	rel := make(map[uint64]string, len(ids))
	remarks := make(map[uint64]string, len(ids))
	for _, id := range ids {
		rel[id] = RelationNone
	}
	if len(ids) == 0 {
		return rel, remarks
	}

	friendships, err := s.friends.ListByFriendIDs(ctx, meID, ids)
	if err != nil {
		s.log.Warn("list friendships for relation failed", "err", err)
	}
	for i := range friendships {
		f := &friendships[i]
		rel[f.FriendID] = RelationFriend
		if f.Remark != "" {
			remarks[f.FriendID] = f.Remark
		}
	}

	// 我拉黑的人：关系标记为 blocked，且优先于待处理申请展示（拉黑后不允许再加）。
	blocked, err := s.friends.ListBlockedFriendIDs(ctx, meID, ids)
	if err != nil {
		s.log.Warn("list blocked relations failed", "err", err)
	}
	blockedIDs := make(map[uint64]bool, len(blocked))
	for _, id := range blocked {
		blockedIDs[id] = true
		rel[id] = RelationBlocked
	}

	pending, err := s.friends.ListPendingBetween(ctx, meID, ids)
	if err != nil {
		s.log.Warn("list pending requests failed", "err", err)
	}
	for i := range pending {
		p := &pending[i]
		if rel[p.ToUserID] == RelationFriend || blockedIDs[p.ToUserID] {
			continue
		}
		if p.FromUserID == meID {
			rel[p.ToUserID] = RelationPendingSent
		} else if !blockedIDs[p.FromUserID] {
			rel[p.FromUserID] = RelationPendingReceived
		}
	}
	return rel, remarks
}
