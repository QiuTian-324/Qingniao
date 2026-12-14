package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"gorm.io/gorm"

	"im/server/internal/dto"
	"im/server/internal/model"
	"im/server/internal/pkg/errcode"
	"im/server/internal/repository"
)

const maxMomentImages = 9

// MomentService 朋友圈：动态、点赞、评论与可见范围。
type MomentService struct {
	users   *repository.UserRepo
	friends *repository.FriendRepo
	moments *repository.MomentRepo
	chats   *repository.ChatRepo
	pusher  Pusher
	log     *slog.Logger
}

func NewMomentService(users *repository.UserRepo, friends *repository.FriendRepo,
	moments *repository.MomentRepo, chats *repository.ChatRepo, pusher Pusher, log *slog.Logger) *MomentService {
	return &MomentService{users: users, friends: friends, moments: moments, chats: chats, pusher: pusher, log: log}
}

func (s *MomentService) friendIDs(ctx context.Context, meID uint64) []uint64 {
	list, err := s.friends.ListByUser(ctx, meID)
	if err != nil {
		s.log.Warn("list friends for moments failed", "err", err)
		return nil
	}
	ids := make([]uint64, 0, len(list))
	for _, f := range list {
		ids = append(ids, f.FriendID)
	}
	return ids
}

func (s *MomentService) friendIDSet(ctx context.Context, meID uint64) map[uint64]bool {
	ids := s.friendIDs(ctx, meID)
	set := make(map[uint64]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

func (s *MomentService) momentUser(u model.User) dto.MomentUser {
	name := u.Nickname
	if name == "" {
		name = u.Username
	}
	return dto.MomentUser{UID: u.UID, Username: u.Username, Nickname: name, Avatar: u.Avatar}
}

func (s *MomentService) userMap(ctx context.Context, ids []uint64) map[uint64]model.User {
	out := make(map[uint64]model.User, len(ids))
	if len(ids) == 0 {
		return out
	}
	users, err := s.users.FindByIDs(ctx, ids)
	if err != nil {
		s.log.Warn("load users for moments failed", "err", err)
		return out
	}
	for _, u := range users {
		out[u.ID] = u
	}
	return out
}

// parseVisibleUsers 解析 DB 中的 JSON 数组（内部 user_id）。
func parseVisibleUsers(raw string) []uint64 {
	var ids []uint64
	if raw == "" || raw == "null" {
		return ids
	}
	_ = json.Unmarshal([]byte(raw), &ids)
	return ids
}

func parseMediaHashes(raw string) []string {
	var hashes []string
	if raw == "" || raw == "null" {
		return hashes
	}
	_ = json.Unmarshal([]byte(raw), &hashes)
	return hashes
}

func containsID(ids []uint64, id uint64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// visibleTo 判断某用户是否能看到该动态（不含好友关系判断，由调用方先保证是好友）。
func visibleTo(m *model.Moment, viewerID uint64) bool {
	if m.AuthorID == viewerID {
		return true
	}
	ids := parseVisibleUsers(m.VisibleUsers)
	switch m.Visibility {
	case model.MomentPublic:
		return true
	case model.MomentPrivate:
		return false
	case model.MomentPartial:
		return containsID(ids, viewerID)
	case model.MomentExcluded:
		return !containsID(ids, viewerID)
	}
	return false
}

// canView 好友关系 + 可见范围的双重校验。
func (s *MomentService) canView(ctx context.Context, m *model.Moment, viewerID uint64) (bool, error) {
	if m.AuthorID == viewerID {
		return true, nil
	}
	ok, err := s.friends.AreFriends(ctx, m.AuthorID, viewerID)
	if err != nil {
		return false, err
	}
	if !ok {
		ok, err = s.friends.AreFriends(ctx, viewerID, m.AuthorID)
		if err != nil || !ok {
			return false, err
		}
	}
	return visibleTo(m, viewerID), nil
}

// buildItems 批量装配动态：作者、图片、点赞、评论各一次查询。
func (s *MomentService) buildItems(ctx context.Context, list []model.Moment, meID uint64) []dto.MomentItem {
	out := make([]dto.MomentItem, 0, len(list))
	if len(list) == 0 {
		return out
	}
	ids := make([]uint64, 0, len(list))
	userIDs := make([]uint64, 0, len(list)*2)
	hashes := make([]string, 0, len(list)*3)
	for i := range list {
		ids = append(ids, list[i].ID)
		userIDs = append(userIDs, list[i].AuthorID)
		hashes = append(hashes, parseMediaHashes(list[i].Media)...)
		userIDs = append(userIDs, parseVisibleUsers(list[i].VisibleUsers)...)
	}
	likes, err := s.moments.ListLikesByMomentIDs(ctx, ids)
	if err != nil {
		s.log.Warn("load moment likes failed", "err", err)
	}
	comments, err := s.moments.ListCommentsByMomentIDs(ctx, ids)
	if err != nil {
		s.log.Warn("load moment comments failed", "err", err)
	}
	for _, l := range likes {
		userIDs = append(userIDs, l.UserID)
	}
	for _, c := range comments {
		userIDs = append(userIDs, c.UserID)
	}
	users := s.userMap(ctx, userIDs)

	files, err := s.moments.GetFilesByHashes(ctx, hashes)
	if err != nil {
		s.log.Warn("load moment files failed", "err", err)
	}
	fileMap := make(map[string]model.File, len(files))
	for _, f := range files {
		fileMap[f.Hash] = f
	}

	likeMap := make(map[uint64][]model.MomentLike, len(list))
	for _, l := range likes {
		likeMap[l.MomentID] = append(likeMap[l.MomentID], l)
	}
	commentByID := make(map[uint64]model.MomentComment, len(comments))
	for _, c := range comments {
		commentByID[c.ID] = c
	}
	commentMap := make(map[uint64][]model.MomentComment, len(list))
	for _, c := range comments {
		commentMap[c.MomentID] = append(commentMap[c.MomentID], c)
	}

	for i := range list {
		m := &list[i]
		item := dto.MomentItem{
			ID: m.ID, Author: s.momentUser(users[m.AuthorID]),
			Content: m.Content, Visibility: m.Visibility,
			LikeCount: m.LikeCount, CommentCount: m.CommentCount,
			Mine: m.AuthorID == meID, CreatedAt: m.CreatedAt,
			Media: []dto.MomentMedia{}, LikeUsers: []dto.MomentUser{},
			Comments: []dto.MomentCommentItem{}, VisibleUsers: []string{},
		}
		for _, h := range parseMediaHashes(m.Media) {
			media := dto.MomentMedia{Hash: h, URL: "/api/v1/files/" + h}
			if f, ok := fileMap[h]; ok {
				media.Size, media.Mime = f.Size, f.Mime
				media.Width, media.Height = f.Width, f.Height
				if f.ThumbPath != "" {
					media.ThumbURL = "/api/v1/files/" + h + "/thumb"
				}
			}
			item.Media = append(item.Media, media)
		}
		if item.Mine {
			// 只有作者本人需要看到自己选定的名单，用于再次编辑/展示
			for _, uid := range parseVisibleUsers(m.VisibleUsers) {
				if u, ok := users[uid]; ok {
					item.VisibleUsers = append(item.VisibleUsers, u.UID)
				}
			}
		}
		for _, l := range likeMap[m.ID] {
			if l.UserID == meID {
				item.Liked = true
			}
			item.LikeUsers = append(item.LikeUsers, s.momentUser(users[l.UserID]))
		}
		for _, c := range commentMap[m.ID] {
			ci := dto.MomentCommentItem{
				ID: c.ID, User: s.momentUser(users[c.UserID]),
				Content: c.Content, ReplyTo: c.ReplyTo,
				Mine: c.UserID == meID || m.AuthorID == meID, CreatedAt: c.CreatedAt,
			}
			if c.ReplyTo != nil {
				if src, ok := commentByID[*c.ReplyTo]; ok {
					u := s.momentUser(users[src.UserID])
					ci.ReplyToUser = &u
				}
			}
			item.Comments = append(item.Comments, ci)
		}
		out = append(out, item)
	}
	return out
}

// List 好友动态流；uid 非空时只看此人。
func (s *MomentService) List(ctx context.Context, meID uint64, q dto.MomentQuery) (*dto.MomentListResp, error) {
	q.Normalize()
	var (
		list  []model.Moment
		total int64
		err   error
	)
	if q.UID != "" {
		author, e := s.users.FindByUID(ctx, q.UID)
		if e != nil {
			return nil, errcode.ErrUserNotFound
		}
		list, total, err = s.moments.ListByAuthor(ctx, meID, author.ID, q.Offset(), q.PageSize)
	} else {
		list, total, err = s.moments.ListFeed(ctx, meID, s.friendIDs(ctx, meID), q.Offset(), q.PageSize)
	}
	if err != nil {
		s.log.Error("list moments failed", "err", err)
		return nil, errcode.ErrInternal
	}
	return &dto.MomentListResp{
		Total: int(total), Page: q.Page, PageSize: q.PageSize,
		List: s.buildItems(ctx, list, meID),
	}, nil
}

func (s *MomentService) Get(ctx context.Context, meID, id uint64) (*dto.MomentItem, error) {
	m, err := s.moments.Get(ctx, id)
	if err != nil {
		return nil, errcode.ErrMomentNotFound
	}
	ok, err := s.canView(ctx, m, meID)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if !ok {
		return nil, errcode.ErrMomentNoAccess
	}
	items := s.buildItems(ctx, []model.Moment{*m}, meID)
	return &items[0], nil
}

// Create 发布动态：图片必须是已上传的图片文件，按引用计数托管。
func (s *MomentService) Create(ctx context.Context, me CurrentUser, req *dto.CreateMomentReq) (*dto.MomentItem, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" && len(req.MediaHashes) == 0 {
		return nil, errcode.ErrParam.WithMsg("动态内容不能为空")
	}
	if len(req.MediaHashes) > maxMomentImages {
		return nil, errcode.ErrParam.WithMsg("最多只能上传 9 张图片")
	}
	seen := make(map[string]bool, len(req.MediaHashes))
	hashes := make([]string, 0, len(req.MediaHashes))
	for _, h := range req.MediaHashes {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" || seen[h] {
			continue
		}
		f, err := s.chats.GetFileByHash(ctx, h)
		if err != nil {
			return nil, errcode.ErrParam.WithMsg("图片不存在，请先上传")
		}
		if f.Kind != model.FileKindImage {
			return nil, errcode.ErrParam.WithMsg("动态只支持图片")
		}
		seen[h] = true
		hashes = append(hashes, h)
	}

	visibility := req.Visibility
	visibleIDs := make([]uint64, 0, len(req.VisibleUsers))
	if visibility == model.MomentPartial || visibility == model.MomentExcluded {
		if len(req.VisibleUsers) == 0 {
			return nil, errcode.ErrParam.WithMsg("请选择可见或不可见的联系人")
		}
		seenUID := make(map[string]bool, len(req.VisibleUsers))
		for _, uid := range req.VisibleUsers {
			uid = strings.TrimSpace(uid)
			if uid == "" || seenUID[uid] {
				continue
			}
			u, err := s.users.FindByUID(ctx, uid)
			if err != nil {
				return nil, errcode.ErrTargetNotFound.WithMsg("用户不存在：" + uid)
			}
			seenUID[uid] = true
			visibleIDs = append(visibleIDs, u.ID)
		}
		if len(visibleIDs) == 0 {
			return nil, errcode.ErrParam.WithMsg("请选择可见或不可见的联系人")
		}
	}

	mediaJSON, _ := json.Marshal(hashes)
	visibleJSON, _ := json.Marshal(visibleIDs)
	m := &model.Moment{
		AuthorID: me.ID, Content: content,
		Media: string(mediaJSON), Visibility: visibility, VisibleUsers: string(visibleJSON),
	}
	if err := s.moments.Create(ctx, m); err != nil {
		s.log.Error("create moment failed", "err", err)
		return nil, errcode.ErrInternal
	}
	for _, h := range hashes {
		_ = s.chats.IncrFileRef(ctx, h)
	}

	// 只推给真正能看到这条动态的好友
	for fid := range s.friendIDSet(ctx, me.ID) {
		if !visibleTo(m, fid) {
			continue
		}
		if u, err := s.users.FindByID(ctx, fid); err == nil {
			s.pusher.Push(u.UID, "moment.new", map[string]any{
				"momentId": m.ID, "authorUid": me.UID, "preview": momentPreview(content),
			})
		}
	}
	items := s.buildItems(ctx, []model.Moment{*m}, me.ID)
	return &items[0], nil
}

func momentPreview(content string) string {
	r := []rune(strings.TrimSpace(content))
	if len(r) > 30 {
		return string(r[:30]) + "…"
	}
	return string(r)
}

func (s *MomentService) Delete(ctx context.Context, me CurrentUser, id uint64) error {
	m, err := s.moments.Get(ctx, id)
	if err != nil {
		return errcode.ErrMomentNotFound
	}
	if m.AuthorID != me.ID {
		return errcode.ErrForbidden.WithMsg("只能删除自己的动态")
	}
	if err := s.moments.Delete(ctx, id); err != nil {
		s.log.Error("delete moment failed", "err", err)
		return errcode.ErrInternal
	}
	for _, h := range parseMediaHashes(m.Media) {
		_ = s.chats.DecrFileRef(ctx, h)
	}
	return nil
}

func (s *MomentService) requireVisible(ctx context.Context, meID, momentID uint64) (*model.Moment, error) {
	m, err := s.moments.Get(ctx, momentID)
	if err != nil {
		return nil, errcode.ErrMomentNotFound
	}
	ok, err := s.canView(ctx, m, meID)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if !ok {
		return nil, errcode.ErrMomentNoAccess
	}
	return m, nil
}

// SetLike 点赞 / 取消点赞。
func (s *MomentService) SetLike(ctx context.Context, me CurrentUser, id uint64, like bool) (*dto.MomentLikeResp, error) {
	m, err := s.requireVisible(ctx, me.ID, id)
	if err != nil {
		return nil, err
	}
	if like {
		_, err = s.moments.Like(ctx, id, me.ID)
	} else {
		_, err = s.moments.Unlike(ctx, id, me.ID)
	}
	if err != nil {
		s.log.Error("toggle moment like failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if latest, err := s.moments.Get(ctx, id); err == nil {
		m = latest
	}
	likes, _ := s.moments.ListLikesByMomentIDs(ctx, []uint64{id})
	userIDs := make([]uint64, 0, len(likes))
	for _, l := range likes {
		userIDs = append(userIDs, l.UserID)
	}
	users := s.userMap(ctx, userIDs)
	resp := &dto.MomentLikeResp{MomentID: id, Liked: like, LikeCount: m.LikeCount, LikeUsers: []dto.MomentUser{}}
	for _, l := range likes {
		resp.LikeUsers = append(resp.LikeUsers, s.momentUser(users[l.UserID]))
	}
	// 作者收到提醒（自己点赞自己不用提醒）
	if like && m.AuthorID != me.ID {
		if author, err := s.users.FindByID(ctx, m.AuthorID); err == nil {
			s.pusher.Push(author.UID, "moment.like", map[string]any{"momentId": id, "fromUid": me.UID})
		}
	}
	return resp, nil
}

// Comment 发表评论 / 回复。
func (s *MomentService) Comment(ctx context.Context, me CurrentUser, id uint64, req *dto.CreateCommentReq) (*dto.MomentCommentItem, error) {
	m, err := s.requireVisible(ctx, me.ID, id)
	if err != nil {
		return nil, err
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errcode.ErrParam.WithMsg("评论内容不能为空")
	}
	var replySrc *model.MomentComment
	if req.ReplyTo != nil {
		src, err := s.moments.GetComment(ctx, *req.ReplyTo)
		if err != nil || src.MomentID != id {
			return nil, errcode.ErrParam.WithMsg("被回复的评论不存在")
		}
		replySrc = src
	}
	c := &model.MomentComment{MomentID: id, UserID: me.ID, ReplyTo: req.ReplyTo, Content: content}
	if err := s.moments.CreateComment(ctx, c); err != nil {
		s.log.Error("create moment comment failed", "err", err)
		return nil, errcode.ErrInternal
	}
	users := s.userMap(ctx, []uint64{me.ID})
	item := dto.MomentCommentItem{
		ID: c.ID, User: s.momentUser(users[me.ID]), Content: c.Content,
		ReplyTo: c.ReplyTo, Mine: true, CreatedAt: c.CreatedAt,
	}
	if replySrc != nil {
		if u, err := s.users.FindByID(ctx, replySrc.UserID); err == nil {
			ru := s.momentUser(*u)
			item.ReplyToUser = &ru
			if replySrc.UserID != me.ID {
				s.pusher.Push(ru.UID, "moment.comment", map[string]any{"momentId": id, "fromUid": me.UID})
			}
		}
	} else if m.AuthorID != me.ID {
		if author, err := s.users.FindByID(ctx, m.AuthorID); err == nil {
			s.pusher.Push(author.UID, "moment.comment", map[string]any{"momentId": id, "fromUid": me.UID})
		}
	}
	return &item, nil
}

// DeleteComment 评论作者或动态作者都可删除。
func (s *MomentService) DeleteComment(ctx context.Context, me CurrentUser, id, commentID uint64) error {
	m, err := s.moments.Get(ctx, id)
	if err != nil {
		return errcode.ErrMomentNotFound
	}
	c, err := s.moments.GetComment(ctx, commentID)
	if err != nil || c.MomentID != id {
		return errcode.ErrNotFound.WithMsg("评论不存在")
	}
	if c.UserID != me.ID && m.AuthorID != me.ID {
		return errcode.ErrForbidden.WithMsg("只能删除自己的评论")
	}
	if err := s.moments.DeleteComment(ctx, commentID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errcode.ErrNotFound.WithMsg("评论不存在")
		}
		s.log.Error("delete moment comment failed", "err", err)
		return errcode.ErrInternal
	}
	return nil
}
