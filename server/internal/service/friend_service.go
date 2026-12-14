package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"im/server/internal/cache"
	"im/server/internal/dto"
	"im/server/internal/model"
	"im/server/internal/pkg/errcode"
	"im/server/internal/repository"
)

const (
	requestLimitPerDay = 3
	requestLimitWindow = 24 * time.Hour
	// unreadSyncTTL 未读缓存快照的有效期，超时回源 DB 校正（缓存被清但残留正数时也能恢复）。
	unreadSyncTTL = 60 * time.Second
	// requestExpireAfter 好友申请超过该时长未处理自动过期。
	requestExpireAfter = 7 * 24 * time.Hour
)

type FriendService struct {
	users   *repository.UserRepo
	friends *repository.FriendRepo
	cache   *cache.Client
	pusher  Pusher
	log     *slog.Logger

	expireMu      sync.Mutex
	lastExpireRun time.Time
}

func NewFriendService(users *repository.UserRepo, friends *repository.FriendRepo, c *cache.Client, pusher Pusher, log *slog.Logger) *FriendService {
	return &FriendService{users: users, friends: friends, cache: c, pusher: pusher, log: log}
}

// expireStale 惰性清理过期申请。用互斥锁 + 节流间隔避免每次请求都扫库。
// 每个用户 uid 的未读缓存按受影响条数扣减，并向接收方推送过期事件刷新列表。
func (s *FriendService) expireStale(ctx context.Context) {
	s.expireMu.Lock()
	if time.Since(s.lastExpireRun) < time.Minute {
		s.expireMu.Unlock()
		return
	}
	s.lastExpireRun = time.Now()
	s.expireMu.Unlock()

	affected, err := s.friends.ExpireStale(ctx, time.Now().Add(-requestExpireAfter))
	if err != nil {
		s.log.Warn("expire friend requests failed", "err", err)
		return
	}
	for userID, count := range affected {
		uid := s.uidOfUser(ctx, userID)
		s.cache.DecrFriendReqUnread(ctx, uid, count)
		s.push(uid, "friend_request.expired", map[string]any{"count": count})
	}
}

// ---- 好友列表 ----

func (s *FriendService) List(ctx context.Context, meID uint64) (*dto.FriendListResp, error) {
	list, err := s.friends.ListByUser(ctx, meID)
	if err != nil {
		s.log.Error("list friends failed", "err", err)
		return nil, errcode.ErrInternal
	}

	friendIDs := make([]uint64, 0, len(list))
	for i := range list {
		friendIDs = append(friendIDs, list[i].FriendID)
	}
	users, err := s.users.FindByIDs(ctx, friendIDs)
	if err != nil {
		s.log.Error("load friend users failed", "err", err)
		return nil, errcode.ErrInternal
	}
	userMap := make(map[uint64]*model.User, len(users))
	uids := make([]string, 0, len(users))
	for i := range users {
		userMap[users[i].ID] = &users[i]
		uids = append(uids, users[i].UID)
	}
	onlineMap := s.cache.BatchOnline(ctx, uids)

	items := make([]dto.FriendItem, 0, len(list))
	groupCounter := map[string]int{}
	for i := range list {
		f := &list[i]
		u, ok := userMap[f.FriendID]
		if !ok {
			continue
		}
		group := f.GroupName
		if group == "" {
			group = model.DefaultFriendGroup
		}
		groupCounter[group]++

		items = append(items, dto.FriendItem{
			UID:       u.UID,
			Username:  u.Username,
			Nickname:  u.Nickname,
			Remark:    f.Remark,
			Avatar:    u.Avatar,
			Signature: u.Signature,
			GroupName: group,
			IsStar:    f.IsStar,
			Online:    onlineMap[u.UID],
			CreatedAt: f.CreatedAt,
		})
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].IsStar != items[j].IsStar {
			return items[i].IsStar
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})

	groups := s.buildGroups(ctx, meID, groupCounter)

	return &dto.FriendListResp{Total: len(items), Groups: groups, List: items}, nil
}

// buildGroups 合并默认分组、friend_groups 表中定义的分组、以及好友实际使用的分组。
// 即使某个分组当前没有成员也返回，便于前端展示与管理。
func (s *FriendService) buildGroups(ctx context.Context, meID uint64, counter map[string]int) []dto.FriendGroup {
	defined, err := s.friends.ListGroups(ctx, meID)
	if err != nil {
		s.log.Warn("list friend groups failed", "err", err)
		defined = nil
	}

	seen := map[string]bool{}
	out := make([]dto.FriendGroup, 0, len(counter)+len(defined)+1)
	out = append(out, dto.FriendGroup{
		Name:  model.DefaultFriendGroup,
		Count: counter[model.DefaultFriendGroup],
		Sort:  -1,
	})
	seen[model.DefaultFriendGroup] = true

	for _, g := range defined {
		if g.Name == model.DefaultFriendGroup || seen[g.Name] {
			continue
		}
		out = append(out, dto.FriendGroup{Name: g.Name, Count: counter[g.Name], Sort: g.Sort})
		seen[g.Name] = true
	}

	// 历史数据里可能存在未登记的分组名，补齐展示。
	extra := make([]string, 0, len(counter))
	for name := range counter {
		if !seen[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		out = append(out, dto.FriendGroup{Name: name, Count: counter[name], Sort: 999})
	}
	return out
}

// ---- 好友分组管理 ----

func (s *FriendService) ListGroups(ctx context.Context, meID uint64) (*dto.GroupListResp, error) {
	// 统计每个分组的成员数：一次查全量好友关系后在内存里聚合。
	list, err := s.friends.ListByUser(ctx, meID)
	if err != nil {
		s.log.Error("list friends for group count failed", "err", err)
		return nil, errcode.ErrInternal
	}
	counter := map[string]int{}
	for i := range list {
		g := list[i].GroupName
		if g == "" {
			g = model.DefaultFriendGroup
		}
		counter[g]++
	}
	out := s.buildGroups(ctx, meID, counter)
	return &dto.GroupListResp{Groups: out}, nil
}

func (s *FriendService) CreateGroup(ctx context.Context, meID uint64, name string) (*dto.FriendGroup, error) {
	name = strings.TrimSpace(name)
	if e := validateGroupName(name); e != nil {
		return nil, e
	}
	if name == model.DefaultFriendGroup {
		return nil, errcode.ErrGroupExists
	}
	if _, err := s.friends.GetGroup(ctx, meID, name); err == nil {
		return nil, errcode.ErrGroupExists
	}
	// 取当前最大 sort + 1 追加到末尾。
	defined, err := s.friends.ListGroups(ctx, meID)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	sortVal := 0
	for i := range defined {
		if defined[i].Sort >= sortVal {
			sortVal = defined[i].Sort + 1
		}
	}
	g := &model.FriendGroup{UserID: meID, Name: name, Sort: sortVal}
	if err := s.friends.CreateGroup(ctx, g); err != nil {
		if isDuplicated(err) {
			return nil, errcode.ErrGroupExists
		}
		s.log.Error("create group failed", "err", err)
		return nil, errcode.ErrInternal
	}
	return &dto.FriendGroup{Name: g.Name, Count: 0, Sort: g.Sort}, nil
}

func (s *FriendService) RenameGroup(ctx context.Context, meID uint64, oldName, newName string) error {
	oldName = strings.TrimSpace(oldName)
	newName = strings.TrimSpace(newName)
	if oldName == "" || oldName == model.DefaultFriendGroup {
		return errcode.ErrGroupDefault
	}
	if e := validateGroupName(newName); e != nil {
		return e
	}
	if newName == model.DefaultFriendGroup {
		return errcode.ErrGroupExists
	}
	if _, err := s.friends.GetGroup(ctx, meID, oldName); err != nil {
		return errcode.ErrGroupNotFound
	}
	if newName != oldName {
		if _, err := s.friends.GetGroup(ctx, meID, newName); err == nil {
			return errcode.ErrGroupExists
		}
	}

	err := s.friends.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := s.friends.WithTx(tx)
		if e := txRepo.RenameGroup(ctx, meID, oldName, newName); e != nil {
			return e
		}
		return txRepo.MoveGroup(ctx, meID, oldName, newName)
	})
	if err != nil {
		if isDuplicated(err) {
			return errcode.ErrGroupExists
		}
		s.log.Error("rename group failed", "err", err)
		return errcode.ErrInternal
	}
	return nil
}

func (s *FriendService) DeleteGroup(ctx context.Context, meID uint64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || name == model.DefaultFriendGroup {
		return errcode.ErrGroupDefault
	}
	if _, err := s.friends.GetGroup(ctx, meID, name); err != nil {
		return errcode.ErrGroupNotFound
	}

	err := s.friends.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := s.friends.WithTx(tx)
		// 组内成员移回默认分组，不删除好友关系。
		if e := txRepo.MoveGroup(ctx, meID, name, model.DefaultFriendGroup); e != nil {
			return e
		}
		return txRepo.DeleteGroup(ctx, meID, name)
	})
	if err != nil {
		s.log.Error("delete group failed", "err", err)
		return errcode.ErrInternal
	}
	return nil
}

func (s *FriendService) MoveFriends(ctx context.Context, meID uint64, uids []string, groupName string) (*dto.MoveFriendsResp, error) {
	groupName = strings.TrimSpace(groupName)
	if groupName == "" {
		groupName = model.DefaultFriendGroup
	}
	if groupName != model.DefaultFriendGroup {
		if e := validateGroupName(groupName); e != nil {
			return nil, e
		}
		if _, err := s.friends.GetGroup(ctx, meID, groupName); err != nil {
			return nil, errcode.ErrGroupNotFound
		}
	}
	resp := &dto.MoveFriendsResp{FailedUIDs: []string{}}
	for _, uid := range uids {
		target, err := s.mustFriend(ctx, "", meID, uid)
		if err != nil {
			resp.FailedUIDs = append(resp.FailedUIDs, uid)
			continue
		}
		if err := s.friends.SetFriendGroup(ctx, meID, target.ID, groupName); err != nil {
			resp.FailedUIDs = append(resp.FailedUIDs, uid)
			continue
		}
		resp.SuccessCount++
	}
	return resp, nil
}

// ---- 黑名单 ----

func (s *FriendService) ListBlocked(ctx context.Context, meID uint64) (*dto.BlockedListResp, error) {
	rows, err := s.friends.ListBlocked(ctx, meID)
	if err != nil {
		s.log.Error("list blocked failed", "err", err)
		return nil, errcode.ErrInternal
	}
	ids := make([]uint64, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].FriendID)
	}
	users, err := s.users.FindByIDs(ctx, ids)
	if err != nil {
		s.log.Error("load blocked users failed", "err", err)
		return nil, errcode.ErrInternal
	}
	userMap := make(map[uint64]*model.User, len(users))
	for i := range users {
		userMap[users[i].ID] = &users[i]
	}
	list := make([]dto.BlockedItem, 0, len(rows))
	for i := range rows {
		u, ok := userMap[rows[i].FriendID]
		if !ok {
			continue
		}
		list = append(list, dto.BlockedItem{
			UID:       u.UID,
			Username:  u.Username,
			Nickname:  u.Nickname,
			Avatar:    u.Avatar,
			BlockedAt: rows[i].UpdatedAt,
		})
	}
	return &dto.BlockedListResp{Total: len(list), List: list}, nil
}

func (s *FriendService) Block(ctx context.Context, meID uint64, meUID, friendUID string) error {
	target, err := s.users.FindByUID(ctx, strings.TrimSpace(friendUID))
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return errcode.ErrTargetNotFound
		}
		return errcode.ErrInternal
	}
	if target.ID == meID {
		return errcode.ErrAddSelf
	}
	if blocked, _ := s.friends.IsBlocked(ctx, meID, target.ID); blocked {
		return errcode.ErrAlreadyBlocked
	}

	err = s.friends.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := s.friends.WithTx(tx)
		// 只标记「我 → 对方」为拉黑，保留备注；对方那侧删除关系，
		// 这样对方好友列表里不再有我，且 IsBlockedBy 能正确表达「我被对方拉黑」。
		if e := txRepo.UpsertBlocked(ctx, &model.Friendship{
			UserID: meID, FriendID: target.ID, Status: model.FriendStatusBlocked,
		}); e != nil {
			return e
		}
		return txRepo.DeleteRelation(ctx, target.ID, meID)
	})
	if err != nil {
		s.log.Error("block friend failed", "err", err)
		return errcode.ErrInternal
	}
	s.push(target.UID, "friend.blocked", map[string]any{"uid": meUID})
	s.push(meUID, "friend.blocked", map[string]any{"uid": target.UID})
	return nil
}

func (s *FriendService) Unblock(ctx context.Context, meID uint64, meUID, friendUID string) error {
	target, err := s.users.FindByUID(ctx, strings.TrimSpace(friendUID))
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return errcode.ErrTargetNotFound
		}
		return errcode.ErrInternal
	}
	if blocked, _ := s.friends.IsBlocked(ctx, meID, target.ID); !blocked {
		return errcode.ErrNotBlocked
	}
	if err := s.friends.RemoveBlocked(ctx, meID, target.ID); err != nil {
		s.log.Error("unblock friend failed", "err", err)
		return errcode.ErrInternal
	}
	s.push(target.UID, "friend.unblocked", map[string]any{"uid": meUID})
	s.push(meUID, "friend.unblocked", map[string]any{"uid": target.UID})
	return nil
}

// ensureGroup 确保分组存在；不存在则自动创建。用于改备注/同意申请时顺带建立分组。
func (s *FriendService) ensureGroup(ctx context.Context, meID uint64, name string) error {
	if name == "" || name == model.DefaultFriendGroup {
		return nil
	}
	if _, err := s.friends.GetGroup(ctx, meID, name); err == nil {
		return nil
	}
	defined, err := s.friends.ListGroups(ctx, meID)
	if err != nil {
		return err
	}
	sortVal := 0
	for i := range defined {
		if defined[i].Sort >= sortVal {
			sortVal = defined[i].Sort + 1
		}
	}
	return s.friends.CreateGroup(ctx, &model.FriendGroup{UserID: meID, Name: name, Sort: sortVal})
}

func validateGroupName(name string) *errcode.Error {
	if name == "" {
		return errcode.ErrParam.WithMsg("分组名不能为空")
	}
	if len([]rune(name)) > 32 {
		return errcode.ErrParam.WithMsg("分组名最多 32 个字符")
	}
	return nil
}

func (s *FriendService) Update(ctx context.Context, meID uint64, friendUID string, req *dto.UpdateFriendReq) error {
	target, err := s.mustFriend(ctx, "", meID, friendUID)
	if err != nil {
		return err
	}

	fields := map[string]any{}
	if req.Remark != nil {
		r := strings.TrimSpace(*req.Remark)
		if len([]rune(r)) > 32 {
			return errcode.ErrParam.WithMsg("备注名最多 32 个字符")
		}
		fields["remark"] = r
	}
	if req.GroupName != nil {
		g := strings.TrimSpace(*req.GroupName)
		if g == "" {
			g = model.DefaultFriendGroup
		}
		if e := validateGroupName(g); e != nil {
			return e
		}
		if err := s.ensureGroup(ctx, meID, g); err != nil {
			s.log.Warn("ensure group failed on friend update", "err", err)
			return errcode.ErrInternal
		}
		fields["group_name"] = g
	}
	if req.IsStar != nil {
		fields["is_star"] = *req.IsStar
	}
	if len(fields) == 0 {
		return nil
	}

	if err := s.friends.UpdateFields(ctx, meID, target.ID, fields); err != nil {
		s.log.Error("update friend failed", "err", err)
		return errcode.ErrInternal
	}
	return nil
}

func (s *FriendService) Remove(ctx context.Context, meID uint64, friendUID string) error {
	target, err := s.mustFriend(ctx, "", meID, friendUID)
	if err != nil {
		return err
	}
	if err := s.friends.DeletePair(ctx, meID, target.ID); err != nil {
		s.log.Error("delete friend failed", "err", err)
		return errcode.ErrInternal
	}
	meUID := s.uidOfMe(ctx, meID)
	// 双向推送：被删方知道自己被移除，操作方的其它端也同步刷新列表。
	s.push(target.UID, "friend.removed", map[string]any{"uid": meUID})
	s.push(meUID, "friend.removed", map[string]any{"uid": target.UID})
	return nil
}

// ---- 好友申请 ----

func (s *FriendService) CreateRequest(ctx context.Context, meID uint64, meUID string, req *dto.CreateFriendReq) (*dto.CreateFriendResp, error) {
	s.expireStale(ctx)
	toUID := strings.TrimSpace(req.ToUID)
	if toUID == "" {
		return nil, errcode.ErrParam.WithMsg("请选择要添加的用户")
	}
	to, err := s.users.FindByUID(ctx, toUID)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return nil, errcode.ErrTargetNotFound
		}
		s.log.Error("find target user failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if to.ID == meID {
		return nil, errcode.ErrAddSelf
	}
	if to.IsDisabled() {
		return nil, errcode.ErrTargetNotFound
	}

	areFriends, err := s.friends.AreFriends(ctx, meID, to.ID)
	if err != nil {
		s.log.Error("check friendship failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if areFriends {
		return nil, errcode.ErrAlreadyFriend
	}

	// 拉黑关系校验：任一侧拉黑都不允许发起申请。
	if blocked, err := s.friends.IsBlockedBy(ctx, meID, to.ID); err == nil && blocked {
		return nil, errcode.ErrBlockedByUser
	}
	if blocked, err := s.friends.IsBlocked(ctx, meID, to.ID); err == nil && blocked {
		return nil, errcode.ErrAlreadyBlocked
	}

	if _, err := s.friends.GetPending(ctx, to.ID, meID); err == nil {
		return nil, errcode.ErrReversePending
	}
	if _, err := s.friends.GetPending(ctx, meID, to.ID); err == nil {
		return nil, errcode.ErrRequestPending
	}

	// 频控：同一对象 24h 内最多 3 次
	n, err := s.cache.IncrRequestLimit(ctx, meUID, toUID, requestLimitWindow)
	if err == nil && n > requestLimitPerDay {
		return nil, errcode.ErrFriendOpLimit
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		me, e := s.users.FindByID(ctx, meID)
		if e == nil {
			message = "我是 " + me.Nickname
		} else {
			message = "你好，我想加你为好友"
		}
	}
	if len([]rune(message)) > 140 {
		return nil, errcode.ErrParam.WithMsg("验证消息最多 140 个字符")
	}
	remark := strings.TrimSpace(req.Remark)
	if len([]rune(remark)) > 32 {
		return nil, errcode.ErrParam.WithMsg("备注名最多 32 个字符")
	}

	fr := &model.FriendRequest{
		FromUserID: meID,
		ToUserID:   to.ID,
		Message:    message,
		Remark:     remark,
		Source:     "search",
		Status:     model.RequestPending,
	}
	if err := s.friends.CreateRequest(ctx, fr); err != nil {
		s.log.Error("create friend request failed", "err", err)
		return nil, errcode.ErrInternal
	}

	unread := s.cache.IncrFriendReqUnread(ctx, to.UID)
	_ = unread

	// 推送申请通知（含发起人信息，接收方无需再拉接口）
	if me, e := s.users.FindByID(ctx, meID); e == nil {
		s.push(to.UID, "friend_request.new", dto.FriendRequestItem{
			ID:        fr.ID,
			Direction: "received",
			Status:    fr.Status,
			Message:   fr.Message,
			Remark:    fr.Remark,
			CreatedAt: fr.CreatedAt,
			User:      toUserBrief(me),
		})
	}

	return &dto.CreateFriendResp{RequestID: fr.ID, Status: fr.Status, CreatedAt: fr.CreatedAt}, nil
}

func (s *FriendService) ListRequests(ctx context.Context, meID uint64, q dto.FriendRequestQuery) (*dto.FriendRequestListResp, error) {
	s.expireStale(ctx)
	q.Normalize()
	direction := strings.ToLower(strings.TrimSpace(q.Type))
	if direction == "" {
		direction = "received"
	}
	if direction != "received" && direction != "sent" {
		return nil, errcode.ErrParam.WithMsg("type 只能是 received 或 sent")
	}
	status := strings.TrimSpace(q.Status)
	if status != "" {
		n, err := strconv.Atoi(status)
		if err != nil || n < 0 || n > 4 {
			return nil, errcode.ErrParam.WithMsg("status 取值不合法")
		}
	}

	rows, total, err := s.friends.ListRequests(ctx, meID, direction, status, q.Offset(), q.PageSize)
	if err != nil {
		s.log.Error("list friend requests failed", "err", err)
		return nil, errcode.ErrInternal
	}

	// 收集「对方」id 并批量查用户
	otherIDs := make([]uint64, 0, len(rows))
	for i := range rows {
		if direction == "sent" {
			otherIDs = append(otherIDs, rows[i].ToUserID)
		} else {
			otherIDs = append(otherIDs, rows[i].FromUserID)
		}
	}
	users, err := s.users.FindByIDs(ctx, otherIDs)
	if err != nil {
		s.log.Error("load request users failed", "err", err)
		return nil, errcode.ErrInternal
	}
	userMap := make(map[uint64]dto.UserBrief, len(users))
	for i := range users {
		userMap[users[i].ID] = toUserBrief(&users[i])
	}

	list := make([]dto.FriendRequestItem, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		var otherID uint64
		if direction == "sent" {
			otherID = r.ToUserID
		} else {
			otherID = r.FromUserID
		}
		list = append(list, dto.FriendRequestItem{
			ID:        r.ID,
			Direction: direction,
			Status:    r.Status,
			Message:   r.Message,
			Remark:    r.Remark,
			CreatedAt: r.CreatedAt,
			User:      userMap[otherID],
		})
	}
	return &dto.FriendRequestListResp{
		Total: int(total), Page: q.Page, PageSize: q.PageSize, List: list,
	}, nil
}

func (s *FriendService) Unread(ctx context.Context, meUID string, meID uint64) *dto.UnreadResp {
	// 先惰性清理过期申请，避免已过期的请求继续计入红点。
	s.expireStale(ctx)

	n, syncedAt := s.cache.GetFriendReqUnreadWithSync(ctx, meUID)
	stale := syncedAt <= 0 || time.Since(time.Unix(syncedAt, 0)) > unreadSyncTTL
	if stale || n <= 0 {
		// 缓存缺失 / 快照过期 / 计数为 0 时回源，并用权威值覆盖缓存。
		if cnt, err := s.friends.CountPendingByTo(ctx, meID); err == nil {
			n = cnt
			s.cache.SetFriendReqUnread(ctx, meUID, cnt)
		}
	}
	if n < 0 {
		n = 0
	}
	return &dto.UnreadResp{PendingReceived: n}
}

func (s *FriendService) Accept(ctx context.Context, meID uint64, meUID string, id uint64, req *dto.AcceptFriendReq) (*dto.AcceptFriendResp, error) {
	friend, err := s.acceptOne(ctx, meID, meUID, id, req.Remark, req.GroupName)
	if err != nil {
		return nil, err
	}
	return &dto.AcceptFriendResp{Friend: *friend}, nil
}

func (s *FriendService) BatchAccept(ctx context.Context, meID uint64, meUID string, ids []uint64) (*dto.BatchAcceptResp, error) {
	if len(ids) == 0 {
		return nil, errcode.ErrParam.WithMsg("请选择要同意的申请")
	}
	if len(ids) > 50 {
		return nil, errcode.ErrParam.WithMsg("一次最多处理 50 条申请")
	}
	resp := &dto.BatchAcceptResp{FailedIDs: []uint64{}, Friends: []dto.FriendItem{}}
	for _, id := range ids {
		f, err := s.acceptOne(ctx, meID, meUID, id, "", "")
		if err != nil {
			resp.FailedIDs = append(resp.FailedIDs, id)
			continue
		}
		resp.SuccessCount++
		resp.Friends = append(resp.Friends, *f)
	}
	return resp, nil
}

func (s *FriendService) Reject(ctx context.Context, meID uint64, id uint64) error {
	fr, err := s.friends.GetRequest(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return errcode.ErrRequestHandled
		}
		s.log.Error("get request failed", "err", err)
		return errcode.ErrInternal
	}
	if fr.ToUserID != meID || fr.Status != model.RequestPending {
		return errcode.ErrRequestHandled
	}

	now := time.Now()
	if err := s.friends.UpdateRequest(ctx, id, map[string]any{
		"status":     model.RequestRejected,
		"handled_at": now,
	}); err != nil {
		s.log.Error("reject request failed", "err", err)
		return errcode.ErrInternal
	}

	if me, e := s.users.FindByID(ctx, meID); e == nil {
		s.cache.DecrFriendReqUnread(ctx, me.UID, 1)
		fromUID := s.uidOfUser(ctx, fr.FromUserID)
		payload := map[string]any{"requestId": id, "direction": "sent"}
		s.push(fromUID, "friend_request.rejected", payload)
		// 操作方自身其它端同步列表（本端由接口成功后主动刷新）。
		s.push(me.UID, "friend_request.handled", map[string]any{"requestId": id, "action": "rejected"})
	}
	return nil
}

func (s *FriendService) Cancel(ctx context.Context, meID uint64, id uint64) error {
	fr, err := s.friends.GetRequest(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return errcode.ErrRequestHandled
		}
		s.log.Error("get request failed", "err", err)
		return errcode.ErrInternal
	}
	if fr.FromUserID != meID || fr.Status != model.RequestPending {
		return errcode.ErrRequestHandled
	}
	if err := s.friends.UpdateRequest(ctx, id, map[string]any{
		"status":     model.RequestCanceled,
		"handled_at": time.Now(),
	}); err != nil {
		s.log.Error("cancel request failed", "err", err)
		return errcode.ErrInternal
	}
	// 接收方未读数减一
	toUID := s.uidOfUser(ctx, fr.ToUserID)
	s.cache.DecrFriendReqUnread(ctx, toUID, 1)
	s.push(toUID, "friend_request.canceled", map[string]any{"requestId": id, "direction": "received"})
	s.push(s.uidOfUser(ctx, fr.FromUserID), "friend_request.handled", map[string]any{"requestId": id, "action": "canceled"})
	return nil
}

// acceptOne 同意申请：状态流转 + 双向关系建立 + 通知，全部在一个事务内。
func (s *FriendService) acceptOne(ctx context.Context, meID uint64, meUID string, id uint64, remark, groupName string) (*dto.FriendItem, error) {
	fr, err := s.friends.GetRequest(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return nil, errcode.ErrRequestHandled
		}
		s.log.Error("get request failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if fr.ToUserID != meID {
		return nil, errcode.ErrForbidden
	}
	if fr.Status != model.RequestPending {
		return nil, errcode.ErrRequestHandled
	}

	fromUser, err := s.users.FindByID(ctx, fr.FromUserID)
	if err != nil {
		return nil, errcode.ErrTargetNotFound
	}
	me, err := s.users.FindByID(ctx, meID)
	if err != nil {
		return nil, errcode.ErrUserNotFound
	}

	if remark = strings.TrimSpace(remark); remark == "" {
		// 优先用申请人填写的备注建议，其次用昵称
		remark = fr.Remark
	}
	if remark == "" {
		remark = fromUser.Nickname
	}
	if len([]rune(remark)) > 32 {
		return nil, errcode.ErrParam.WithMsg("备注名最多 32 个字符")
	}
	groupName = strings.TrimSpace(groupName)
	if groupName == "" {
		groupName = model.DefaultFriendGroup
	}
	if e := validateGroupName(groupName); e != nil {
		return nil, e
	}
	if err := s.ensureGroup(ctx, meID, groupName); err != nil {
		s.log.Warn("ensure group failed on accept", "err", err)
		return nil, errcode.ErrInternal
	}

	now := time.Now()
	err = s.friends.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := s.friends.WithTx(tx)
		if err := txRepo.UpdateRequest(ctx, id, map[string]any{
			"status":     model.RequestAccepted,
			"handled_at": now,
		}); err != nil {
			return err
		}
		// 我 → 对方
		if err := txRepo.Upsert(ctx, &model.Friendship{
			UserID:    meID,
			FriendID:  fromUser.ID,
			Remark:    remark,
			GroupName: groupName,
			IsStar:    false,
			Status:    model.FriendStatusNormal,
		}); err != nil {
			return err
		}
		// 对方 → 我
		if err := txRepo.Upsert(ctx, &model.Friendship{
			UserID:    fromUser.ID,
			FriendID:  meID,
			Remark:    me.Nickname,
			GroupName: model.DefaultFriendGroup,
			IsStar:    false,
			Status:    model.FriendStatusNormal,
		}); err != nil {
			return err
		}
		return txRepo.CloseOtherPending(ctx, meID, fromUser.ID, model.RequestAccepted)
	})
	if err != nil {
		s.log.Error("accept friend request failed", "err", err, "requestId", id)
		return nil, errcode.ErrInternal
	}

	s.cache.DecrFriendReqUnread(ctx, meUID, 1)

	friend := dto.FriendItem{
		UID:       fromUser.UID,
		Username:  fromUser.Username,
		Nickname:  fromUser.Nickname,
		Remark:    remark,
		Avatar:    fromUser.Avatar,
		Signature: fromUser.Signature,
		GroupName: groupName,
		IsStar:    false,
		Online:    s.cache.IsOnline(ctx, fromUser.UID),
		CreatedAt: now,
	}
	// 通知双方（申请人在其他端也能立即看到好友）
	s.push(fromUser.UID, "friend_request.accepted", map[string]any{"friend": friend})
	s.push(fromUser.UID, "friend.added", map[string]any{"friend": friend})
	s.push(meUID, "friend.added", map[string]any{"friend": friend})
	s.log.Info("friend accepted", "requestId", id, "from", fromUser.UID, "to", me.UID)
	return &friend, nil
}

// ---- 内部工具 ----

// mustFriend 按 uid 找到好友关系，找不到返回 ErrNotFriend。
func (s *FriendService) mustFriend(ctx context.Context, _ string, meID uint64, friendUID string) (*model.User, error) {
	target, err := s.users.FindByUID(ctx, strings.TrimSpace(friendUID))
	if err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return nil, errcode.ErrTargetNotFound
		}
		s.log.Error("find friend user failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if _, err := s.friends.Get(ctx, meID, target.ID); err != nil {
		if errors.Is(err, repository.ErrRecordNotFound) {
			return nil, errcode.ErrNotFriend
		}
		return nil, errcode.ErrInternal
	}
	return target, nil
}

func (s *FriendService) push(uid, event string, data any) {
	if s.pusher == nil || uid == "" {
		return
	}
	s.pusher.Push(uid, event, data)
}

func (s *FriendService) uidOfUser(ctx context.Context, id uint64) string {
	if u, err := s.users.FindByID(ctx, id); err == nil {
		return u.UID
	}
	return ""
}

func (s *FriendService) uidOfMe(ctx context.Context, id uint64) string {
	return s.uidOfUser(ctx, id)
}

var _ = fmt.Sprintf
