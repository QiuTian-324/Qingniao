package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"im/server/internal/dto"
	"im/server/internal/model"
	"im/server/internal/pkg/errcode"
	"im/server/internal/repository"
)

const (
	recallWindow     = 2 * time.Minute
	groupMemberLimit = 200
)

type ChatService struct {
	users   *repository.UserRepo
	friends *repository.FriendRepo
	chats   *repository.ChatRepo
	pusher  Pusher
	log     *slog.Logger
}

func NewChatService(users *repository.UserRepo, friends *repository.FriendRepo, chats *repository.ChatRepo, pusher Pusher, log *slog.Logger) *ChatService {
	return &ChatService{users: users, friends: friends, chats: chats, pusher: pusher, log: log}
}

func (s *ChatService) uidsByIDs(ctx context.Context, ids []uint64) map[uint64]string {
	out := make(map[uint64]string, len(ids))
	if len(ids) == 0 {
		return out
	}
	users, err := s.users.FindByIDs(ctx, ids)
	if err != nil {
		s.log.Warn("load users for chat failed", "err", err)
		return out
	}
	for _, u := range users {
		out[u.ID] = u.UID
	}
	return out
}

func (s *ChatService) userMap(ctx context.Context, ids []uint64) map[uint64]model.User {
	out := make(map[uint64]model.User, len(ids))
	if len(ids) == 0 {
		return out
	}
	users, err := s.users.FindByIDs(ctx, ids)
	if err != nil {
		s.log.Warn("load users for message failed", "err", err)
		return out
	}
	for _, u := range users {
		out[u.ID] = u
	}
	return out
}

func (s *ChatService) messageItem(m *model.Message, users map[uint64]model.User) dto.MessageItem {
	extra := map[string]any{}
	if m.Extra != "" {
		_ = json.Unmarshal([]byte(m.Extra), &extra)
	}
	u := users[m.SenderID]
	item := dto.MessageItem{
		ID: m.ID, ConversationID: m.ConversationID, SenderUID: u.UID,
		SenderName: u.Nickname, SenderAvatar: u.Avatar,
		ClientMsgID: m.ClientMsgID, Seq: m.Seq, MsgType: m.MsgType,
		Content: m.Content, Extra: extra, ReplyTo: m.ReplyTo,
		Status: m.Status, CreatedAt: m.CreatedAt,
	}
	if u.Username != "" && item.SenderName == "" {
		item.SenderName = u.Username
	}
	return item
}

// replyPreviewOf 生成被引用消息的一行摘要。
func replyPreviewOf(m *model.Message) string {
	switch m.MsgType {
	case model.MsgImage:
		return "[图片]"
	case model.MsgFile:
		return "[文件]"
	case model.MsgVoice:
		return "[语音]"
	}
	r := []rune(m.Content)
	if len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return m.Content
}

// attachReplyPreviews 批量补全引用摘要，items 与 list 必须同序同长。
func (s *ChatService) attachReplyPreviews(ctx context.Context, list []model.Message, items []dto.MessageItem) {
	ids := make([]uint64, 0, len(list))
	for i := range list {
		if i < len(items) && list[i].ReplyTo != nil {
			ids = append(ids, *list[i].ReplyTo)
		}
	}
	if len(ids) == 0 {
		return
	}
	replies, err := s.chats.GetMessagesByIDs(ctx, ids)
	if err != nil {
		s.log.Warn("load reply messages failed", "err", err)
		return
	}
	senderIDs := make([]uint64, 0, len(replies))
	for i := range replies {
		senderIDs = append(senderIDs, replies[i].SenderID)
	}
	users := s.userMap(ctx, senderIDs)
	src := make(map[uint64]model.Message, len(replies))
	for i := range replies {
		src[replies[i].ID] = replies[i]
	}
	for i := range items {
		if i >= len(list) || list[i].ReplyTo == nil {
			continue
		}
		q, ok := src[*list[i].ReplyTo]
		if !ok {
			items[i].ReplyPreview = &dto.ReplyPreview{ID: *list[i].ReplyTo, Preview: "原消息已不存在"}
			continue
		}
		u := users[q.SenderID]
		name := u.Nickname
		if name == "" {
			name = u.Username
		}
		items[i].ReplyPreview = &dto.ReplyPreview{
			ID: q.ID, SenderUID: u.UID, SenderName: name,
			MsgType: q.MsgType, Preview: replyPreviewOf(&q),
		}
	}
}

func (s *ChatService) messageItems(ctx context.Context, list []model.Message) []dto.MessageItem {
	ids := make([]uint64, 0, len(list))
	for _, m := range list {
		ids = append(ids, m.SenderID)
	}
	users := s.userMap(ctx, ids)
	out := make([]dto.MessageItem, 0, len(list))
	for i := range list {
		out = append(out, s.messageItem(&list[i], users))
	}
	s.attachReplyPreviews(ctx, list, out)
	return out
}

func (s *ChatService) memberUIDs(ctx context.Context, convID uint64) []string {
	ids, err := s.chats.ListMemberUserIDs(ctx, convID)
	if err != nil {
		s.log.Warn("list conversation members failed", "err", err, "conv", convID)
		return nil
	}
	uids := s.uidsByIDs(ctx, ids)
	out := make([]string, 0, len(uids))
	for _, uid := range uids {
		out = append(out, uid)
	}
	return out
}

func (s *ChatService) pushToMembers(ctx context.Context, convID uint64, event string, data any, exceptUID string) {
	for _, uid := range s.memberUIDs(ctx, convID) {
		if uid != exceptUID {
			s.pusher.Push(uid, event, data)
		}
	}
}

func (s *ChatService) requireMember(ctx context.Context, convID, userID uint64) (*model.ConversationMember, error) {
	if _, err := s.chats.GetConversation(ctx, convID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.ErrConvNotFound
		}
		return nil, errcode.ErrInternal
	}
	m, err := s.chats.GetMember(ctx, convID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.ErrNotConvMember
		}
		return nil, errcode.ErrInternal
	}
	return m, nil
}

func (s *ChatService) buildConversationItem(ctx context.Context, row repository.ConversationRow, meID uint64) dto.ConversationItem {
	item := dto.ConversationItem{
		ID: row.ID, Type: row.Type, Name: row.Name, Avatar: row.Avatar,
		MemberCount: row.MemberCount, UnreadCount: row.UnreadCount,
		Pinned: row.Pinned, Mute: row.Mute, Draft: row.Draft,
		LastReadSeq: row.LastReadSeq, LastMsgAt: row.LastMsgAt, CreatedAt: row.CreatedAt,
	}
	if row.OwnerID != nil {
		if u, err := s.users.FindByID(ctx, *row.OwnerID); err == nil {
			item.OwnerUID = u.UID
		}
	}
	if row.LastMsgID != nil {
		if m, err := s.chats.GetMessage(ctx, *row.LastMsgID); err == nil {
			users := s.userMap(ctx, []uint64{m.SenderID})
			if m.Status == model.MsgStatusRecalled {
				users[m.SenderID] = model.User{UID: "", Nickname: ""}
			}
			last := s.messageItem(m, users)
			if m.Status == model.MsgStatusRecalled {
				last.Content = "消息已撤回"
				if m.SenderID == meID {
					last.Content = "你撤回了一条消息"
				}
			}
			item.LastMessage = &last
		}
	}
	// 单聊展示对方昵称/备注
	if row.Type == model.ConversationDirect {
		ids, err := s.chats.ListMemberUserIDs(ctx, row.ID)
		if err == nil {
			for _, id := range ids {
				if id == meID {
					continue
				}
				if u, err := s.users.FindByID(ctx, id); err == nil {
					item.PeerUID = u.UID
					item.Name = u.Nickname
					if item.Name == "" {
						item.Name = u.Username
					}
					item.Avatar = u.Avatar
					friends, _ := s.friends.ListByFriendIDs(ctx, meID, []uint64{id})
					if len(friends) > 0 && friends[0].Remark != "" {
						item.Name = friends[0].Remark
					}
				}
			}
		}
	}
	return item
}

func (s *ChatService) conversationItem(ctx context.Context, id, meID uint64) (*dto.ConversationItem, error) {
	var row repository.ConversationRow
	conv, err := s.chats.GetConversation(ctx, id)
	if err != nil {
		return nil, errcode.ErrConvNotFound
	}
	m, err := s.chats.GetMember(ctx, id, meID)
	if err != nil {
		return nil, errcode.ErrNotConvMember
	}
	cnt, _ := s.chats.CountMembers(ctx, id)
	row = repository.ConversationRow{
		ID: conv.ID, Type: conv.Type, Name: conv.Name, Avatar: conv.Avatar,
		OwnerID: conv.OwnerID, LastMsgID: conv.LastMsgID, LastMsgAt: conv.LastMsgAt,
		LastMsgSeq: conv.LastMsgSeq, CreatedAt: conv.CreatedAt,
		UnreadCount: m.UnreadCount, Pinned: m.Pinned, Mute: m.Mute, Draft: m.Draft,
		LastReadSeq: m.LastReadSeq, MemberCount: int(cnt),
	}
	item := s.buildConversationItem(ctx, row, meID)
	return &item, nil
}

// CreateDirect 创建或复用单聊会话。
func (s *ChatService) CreateDirect(ctx context.Context, me CurrentUser, toUID string) (*dto.ConversationItem, error) {
	if toUID == me.UID {
		return nil, errcode.ErrParam.WithMsg("不能和自己创建会话")
	}
	target, err := s.users.FindByUID(ctx, toUID)
	if err != nil {
		return nil, errcode.ErrTargetNotFound
	}
	blockedMine, _ := s.friends.IsBlocked(ctx, me.ID, target.ID)
	blockedThem, _ := s.friends.IsBlockedBy(ctx, me.ID, target.ID)
	if blockedMine || blockedThem {
		return nil, errcode.ErrChatBlocked
	}
	conv, err := s.chats.FindDirectConversation(ctx, me.ID, target.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.ErrInternal
	}
	if conv == nil {
		now := time.Now()
		conv = &model.Conversation{Type: model.ConversationDirect}
		members := []*model.ConversationMember{
			{UserID: me.ID, Role: model.MemberRoleNormal, JoinedAt: now},
			{UserID: target.ID, Role: model.MemberRoleNormal, JoinedAt: now},
		}
		if err := s.chats.CreateConversationWithMembers(ctx, conv, members); err != nil {
			s.log.Error("create direct conversation failed", "err", err)
			return nil, errcode.ErrInternal
		}
		s.pusher.Push(target.UID, "conversation.new", map[string]any{
			"conversationId": conv.ID, "fromUid": me.UID,
		})
	} else {
		// 之前退出的成员重新加入
		_ = s.chats.AddMembers(ctx, conv.ID, []*model.ConversationMember{{UserID: target.ID, JoinedAt: time.Now()}})
	}
	return s.conversationItem(ctx, conv.ID, me.ID)
}

func (s *ChatService) ListConversations(ctx context.Context, meID uint64) (*dto.ConversationListResp, error) {
	rows, err := s.chats.ListConversations(ctx, meID)
	if err != nil {
		s.log.Error("list conversations failed", "err", err)
		return nil, errcode.ErrInternal
	}
	list := make([]dto.ConversationItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, s.buildConversationItem(ctx, row, meID))
	}
	return &dto.ConversationListResp{Total: len(list), List: list}, nil
}

func (s *ChatService) GetConversation(ctx context.Context, meID, id uint64) (*dto.ConversationItem, error) {
	return s.conversationItem(ctx, id, meID)
}

func (s *ChatService) UpdateConversation(ctx context.Context, me CurrentUser, id uint64, req *dto.UpdateConversationReq) (*dto.ConversationItem, error) {
	m, err := s.requireMember(ctx, id, me.ID)
	if err != nil {
		return nil, err
	}
	conv, _ := s.chats.GetConversation(ctx, id)
	if req.Name != nil || req.Avatar != nil {
		if conv.Type != model.ConversationGroup || (m.Role != model.MemberRoleOwner && m.Role != model.MemberRoleAdmin) {
			return nil, errcode.ErrNoGroupPerm
		}
	}
	convFields := map[string]any{}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errcode.ErrParam.WithMsg("群名不能为空")
		}
		convFields["name"] = name
	}
	if req.Avatar != nil {
		convFields["avatar"] = strings.TrimSpace(*req.Avatar)
	}
	if len(convFields) > 0 {
		if err := s.chats.UpdateConversationFields(ctx, id, convFields); err != nil {
			return nil, errcode.ErrInternal
		}
	}
	memberFields := map[string]any{}
	if req.Pinned != nil {
		memberFields["pinned"] = *req.Pinned
	}
	if req.Mute != nil {
		memberFields["mute"] = *req.Mute
	}
	if req.Draft != nil {
		memberFields["draft"] = *req.Draft
	}
	if len(memberFields) > 0 {
		if err := s.chats.UpdateMemberFields(ctx, id, me.ID, memberFields); err != nil {
			return nil, errcode.ErrInternal
		}
	}
	item, err := s.conversationItem(ctx, id, me.ID)
	if err == nil {
		s.pushToMembers(ctx, id, "conversation.updated", map[string]any{"conversation": item}, me.UID)
	}
	return item, err
}

func (s *ChatService) ListMessages(ctx context.Context, meID, id uint64, q dto.MessageQuery) (*dto.MessageListResp, error) {
	if _, err := s.requireMember(ctx, id, meID); err != nil {
		return nil, err
	}
	q.Normalize()
	list, err := s.chats.ListMessages(ctx, id, meID, q)
	if err != nil {
		s.log.Error("list messages failed", "err", err)
		return nil, errcode.ErrInternal
	}
	return &dto.MessageListResp{
		Total: len(list), Page: q.Page, PageSize: q.PageSize,
		List: s.messageItems(ctx, list),
	}, nil
}

func (s *ChatService) SearchMessages(ctx context.Context, meID uint64, q dto.MessageSearchQuery) (*dto.MessageListResp, error) {
	if _, err := s.requireMember(ctx, q.ConversationID, meID); err != nil {
		return nil, err
	}
	q.Normalize()
	list, total, err := s.chats.SearchMessages(ctx, q.ConversationID, meID, q.Keyword, q.Offset(), q.PageSize)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	return &dto.MessageListResp{
		Total: int(total), Page: q.Page, PageSize: q.PageSize,
		List: s.messageItems(ctx, list),
	}, nil
}

func (s *ChatService) SendMessage(ctx context.Context, me CurrentUser, convID uint64, req *dto.SendMessageReq) (*dto.MessageItem, error) {
	m, err := s.requireMember(ctx, convID, me.ID)
	if err != nil {
		return nil, err
	}
	conv, _ := s.chats.GetConversation(ctx, convID)
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errcode.ErrParam.WithMsg("消息内容不能为空")
	}
	if req.MsgType == model.MsgText && len([]rune(content)) > 5000 {
		return nil, errcode.ErrParam.WithMsg("文本消息最多 5000 字")
	}
	// 单聊拉黑拦截
	if conv.Type == model.ConversationDirect {
		ids, _ := s.chats.ListMemberUserIDs(ctx, convID)
		for _, id := range ids {
			if id == me.ID {
				continue
			}
			blockedMine, _ := s.friends.IsBlocked(ctx, me.ID, id)
			blockedThem, _ := s.friends.IsBlockedBy(ctx, me.ID, id)
			if blockedMine || blockedThem {
				return nil, errcode.ErrChatBlocked
			}
		}
	}
	if req.ReplyTo != nil {
		reply, err := s.chats.GetMessage(ctx, *req.ReplyTo)
		if err != nil || reply.ConversationID != convID {
			return nil, errcode.ErrMessageNotFound
		}
	}
	extra := map[string]any{}
	for k, v := range req.Extra {
		extra[k] = v
	}
	if len(req.AtUIDs) > 0 {
		// 对外只暴露 UID，校验用户存在后按 UID 存，前端可直接用来高亮/提醒
		uids := make([]string, 0, len(req.AtUIDs))
		seen := make(map[string]bool, len(req.AtUIDs))
		for _, uid := range req.AtUIDs {
			uid = strings.TrimSpace(uid)
			if uid == "" || seen[uid] {
				continue
			}
			if _, err := s.users.FindByUID(ctx, uid); err == nil {
				seen[uid] = true
				uids = append(uids, uid)
			}
		}
		if len(uids) > 0 {
			extra["atUids"] = uids
		}
	}
	extraJSON := "{}"
	if len(extra) > 0 {
		b, _ := json.Marshal(extra)
		extraJSON = string(b)
	}
	msg := &model.Message{
		ConversationID: convID, SenderID: me.ID, ClientMsgID: req.ClientMsgID,
		MsgType: req.MsgType, Content: content, Extra: extraJSON,
		ReplyTo: req.ReplyTo, Status: model.MsgStatusNormal,
	}
	// 图片/文件/语音：content 必须是已上传的文件 hash
	fileHash := ""
	if req.MsgType == model.MsgImage || req.MsgType == model.MsgFile || req.MsgType == model.MsgVoice {
		fileHash = content
		if _, err := s.chats.GetFileByHash(ctx, fileHash); err != nil {
			return nil, errcode.ErrParam.WithMsg("文件不存在，请先上传")
		}
	}
	saved, created, err := s.chats.SendMessage(ctx, msg)
	if err != nil {
		s.log.Error("send message failed", "err", err)
		return nil, errcode.ErrInternal
	}
	if created && fileHash != "" {
		_ = s.chats.IncrFileRef(ctx, fileHash)
	}
	users := s.userMap(ctx, []uint64{saved.SenderID})
	item := s.messageItem(saved, users)
	if saved.ReplyTo != nil {
		items := []dto.MessageItem{item}
		s.attachReplyPreviews(ctx, []model.Message{*saved}, items)
		item = items[0]
	}
	if !m.Mute {
		// 免打扰只影响接收端提醒，消息仍实时推送；由前端按 mute 决定是否提示
	}
	if created {
		s.pushToMembers(ctx, convID, "message.new", map[string]any{
			"message": item, "conversationId": convID,
		}, "")
	}
	return &item, nil
}

func (s *ChatService) MarkRead(ctx context.Context, me CurrentUser, convID, seq uint64) error {
	if _, err := s.requireMember(ctx, convID, me.ID); err != nil {
		return err
	}
	if err := s.chats.MarkRead(ctx, convID, me.ID, seq); err != nil {
		s.log.Error("mark read failed", "err", err)
		return errcode.ErrInternal
	}
	s.pushToMembers(ctx, convID, "message.read", map[string]any{
		"conversationId": convID, "uid": me.UID, "lastReadSeq": seq,
	}, me.UID)
	return nil
}

func (s *ChatService) Recall(ctx context.Context, me CurrentUser, msgID uint64) error {
	msg, err := s.chats.GetMessage(ctx, msgID)
	if err != nil {
		return errcode.ErrMessageNotFound
	}
	if msg.SenderID != me.ID {
		return errcode.ErrForbidden
	}
	if time.Since(msg.CreatedAt) > recallWindow {
		return errcode.ErrRecallTimeout
	}
	if _, err := s.requireMember(ctx, msg.ConversationID, me.ID); err != nil {
		return err
	}
	if err := s.chats.RecallMessage(ctx, msgID); err != nil {
		return errcode.ErrInternal
	}
	if msg.MsgType == model.MsgImage || msg.MsgType == model.MsgFile || msg.MsgType == model.MsgVoice {
		_ = s.chats.DecrFileRef(ctx, msg.Content)
	}
	s.pushToMembers(ctx, msg.ConversationID, "message.recalled", map[string]any{
		"messageId": msgID, "conversationId": msg.ConversationID,
	}, "")
	return nil
}

func (s *ChatService) DeleteMessage(ctx context.Context, meID, msgID uint64) error {
	msg, err := s.chats.GetMessage(ctx, msgID)
	if err != nil {
		return errcode.ErrMessageNotFound
	}
	if _, err := s.requireMember(ctx, msg.ConversationID, meID); err != nil {
		return err
	}
	if err := s.chats.DeleteMessageForUser(ctx, msgID, meID); err != nil {
		return errcode.ErrInternal
	}
	return nil
}

// ---- 群聊 ----

func (s *ChatService) ListMembers(ctx context.Context, meID, convID uint64) (*dto.MemberListResp, error) {
	if _, err := s.requireMember(ctx, convID, meID); err != nil {
		return nil, err
	}
	members, err := s.chats.ListMembers(ctx, convID)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	ids := make([]uint64, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.UserID)
	}
	users := s.userMap(ctx, ids)
	list := make([]dto.MemberItem, 0, len(members))
	for _, m := range members {
		u := users[m.UserID]
		list = append(list, dto.MemberItem{
			UID: u.UID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar, Role: m.Role,
		})
	}
	return &dto.MemberListResp{List: list}, nil
}

func (s *ChatService) CreateGroup(ctx context.Context, me CurrentUser, req *dto.CreateConversationGroupReq) (*dto.ConversationItem, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errcode.ErrParam.WithMsg("群名不能为空")
	}
	seen := map[string]bool{me.UID: true}
	uids := make([]string, 0, len(req.MemberUIDs))
	for _, uid := range req.MemberUIDs {
		if uid == "" || seen[uid] {
			continue
		}
		seen[uid] = true
		uids = append(uids, uid)
	}
	if len(uids)+1 > groupMemberLimit {
		return nil, errcode.ErrGroupFull
	}
	members := []*model.ConversationMember{{UserID: me.ID, Role: model.MemberRoleOwner, JoinedAt: time.Now()}}
	for _, uid := range uids {
		u, err := s.users.FindByUID(ctx, uid)
		if err != nil {
			return nil, errcode.ErrTargetNotFound.WithMsg("用户不存在：" + uid)
		}
		members = append(members, &model.ConversationMember{UserID: u.ID, Role: model.MemberRoleNormal, JoinedAt: time.Now()})
	}
	owner := me.ID
	conv := &model.Conversation{Type: model.ConversationGroup, Name: name, OwnerID: &owner}
	if err := s.chats.CreateConversationWithMembers(ctx, conv, members); err != nil {
		s.log.Error("create group failed", "err", err)
		return nil, errcode.ErrInternal
	}
	for _, uid := range uids {
		s.pusher.Push(uid, "conversation.new", map[string]any{"conversationId": conv.ID, "fromUid": me.UID})
	}
	return s.conversationItem(ctx, conv.ID, me.ID)
}

func (s *ChatService) resolveUsers(ctx context.Context, uids []string) ([]*model.ConversationMember, error) {
	members := make([]*model.ConversationMember, 0, len(uids))
	for _, uid := range uids {
		u, err := s.users.FindByUID(ctx, uid)
		if err != nil {
			return nil, errcode.ErrTargetNotFound.WithMsg("用户不存在：" + uid)
		}
		members = append(members, &model.ConversationMember{UserID: u.ID, Role: model.MemberRoleNormal, JoinedAt: time.Now()})
	}
	return members, nil
}

func (s *ChatService) InviteMembers(ctx context.Context, me CurrentUser, convID uint64, req *dto.InviteMembersReq) (*dto.ConversationItem, error) {
	m, err := s.requireMember(ctx, convID, me.ID)
	if err != nil {
		return nil, err
	}
	conv, _ := s.chats.GetConversation(ctx, convID)
	if conv.Type != model.ConversationGroup || (m.Role != model.MemberRoleOwner && m.Role != model.MemberRoleAdmin) {
		return nil, errcode.ErrNoGroupPerm
	}
	cnt, _ := s.chats.CountMembers(ctx, convID)
	seen := map[uint64]bool{}
	uids := make([]string, 0, len(req.MemberUIDs))
	for _, uid := range req.MemberUIDs {
		u, err := s.users.FindByUID(ctx, uid)
		if err != nil {
			return nil, errcode.ErrTargetNotFound
		}
		if seen[u.ID] {
			continue
		}
		seen[u.ID] = true
		existing, _ := s.chats.GetMember(ctx, convID, u.ID)
		if existing != nil {
			continue
		}
		uids = append(uids, u.UID)
	}
	if int(cnt)+len(uids) > groupMemberLimit {
		return nil, errcode.ErrGroupFull
	}
	members, err := s.resolveUsers(ctx, uids)
	if err != nil {
		return nil, err
	}
	if len(members) > 0 {
		if err := s.chats.AddMembers(ctx, convID, members); err != nil {
			return nil, errcode.ErrInternal
		}
	}
	for _, uid := range uids {
		s.pusher.Push(uid, "conversation.new", map[string]any{"conversationId": convID, "fromUid": me.UID})
	}
	item, err := s.conversationItem(ctx, convID, me.ID)
	if err == nil {
		s.pushToMembers(ctx, convID, "conversation.updated", map[string]any{"conversation": item}, "")
	}
	return item, err
}

func (s *ChatService) RemoveMember(ctx context.Context, me CurrentUser, convID uint64, targetUID string) error {
	m, err := s.requireMember(ctx, convID, me.ID)
	if err != nil {
		return err
	}
	conv, _ := s.chats.GetConversation(ctx, convID)
	if conv.Type != model.ConversationGroup {
		return errcode.ErrNoGroupPerm
	}
	target, err := s.users.FindByUID(ctx, targetUID)
	if err != nil {
		return errcode.ErrTargetNotFound
	}
	targetMember, err := s.chats.GetMember(ctx, convID, target.ID)
	if err != nil {
		return errcode.ErrNotConvMember
	}
	selfLeave := target.ID == me.ID
	if !selfLeave {
		if m.Role != model.MemberRoleOwner && !(m.Role == model.MemberRoleAdmin && targetMember.Role == model.MemberRoleNormal) {
			return errcode.ErrNoGroupPerm
		}
	}
	if err := s.chats.RemoveMember(ctx, convID, target.ID); err != nil {
		return errcode.ErrInternal
	}
	// 群主退出则转让给剩余第一位成员
	if targetMember.Role == model.MemberRoleOwner {
		ids, _ := s.chats.ListMemberUserIDs(ctx, convID)
		if len(ids) > 0 {
			next := ids[0]
			owner := next
			_ = s.chats.UpdateMemberFields(ctx, convID, next, map[string]any{"role": model.MemberRoleOwner})
			_ = s.chats.UpdateConversationFields(ctx, convID, map[string]any{"owner_id": owner})
		}
	}
	item, _ := s.conversationItem(ctx, convID, me.ID)
	if item != nil {
		s.pushToMembers(ctx, convID, "conversation.updated", map[string]any{"conversation": item}, "")
	}
	s.pusher.Push(targetUID, "conversation.updated", map[string]any{
		"conversationId": convID, "left": true,
	})
	return nil
}

func (s *ChatService) UpdateMemberRole(ctx context.Context, me CurrentUser, convID uint64, targetUID string, role int8) error {
	m, err := s.requireMember(ctx, convID, me.ID)
	if err != nil {
		return err
	}
	conv, _ := s.chats.GetConversation(ctx, convID)
	if conv.Type != model.ConversationGroup || m.Role != model.MemberRoleOwner {
		return errcode.ErrNoGroupPerm
	}
	target, err := s.users.FindByUID(ctx, targetUID)
	if err != nil {
		return errcode.ErrTargetNotFound
	}
	if _, err := s.chats.GetMember(ctx, convID, target.ID); err != nil {
		return errcode.ErrNotConvMember
	}
	if role == model.MemberRoleOwner {
		if conv.OwnerID != nil {
			_ = s.chats.UpdateMemberFields(ctx, convID, *conv.OwnerID, map[string]any{"role": model.MemberRoleNormal})
		}
		_ = s.chats.UpdateConversationFields(ctx, convID, map[string]any{"owner_id": target.ID})
	}
	_ = s.chats.UpdateMemberFields(ctx, convID, target.ID, map[string]any{"role": role})
	item, _ := s.conversationItem(ctx, convID, me.ID)
	if item != nil {
		s.pushToMembers(ctx, convID, "conversation.updated", map[string]any{"conversation": item}, "")
	}
	return nil
}

func (s *ChatService) Forward(ctx context.Context, me CurrentUser, msgID uint64, convIDs []uint64) (*dto.ForwardResp, error) {
	src, err := s.chats.GetMessage(ctx, msgID)
	if err != nil {
		return nil, errcode.ErrMessageNotFound
	}
	if _, err := s.requireMember(ctx, src.ConversationID, me.ID); err != nil {
		return nil, err
	}
	resp := &dto.ForwardResp{FailedIDs: []uint64{}, Messages: []dto.MessageItem{}}
	for _, convID := range convIDs {
		if _, err := s.requireMember(ctx, convID, me.ID); err != nil {
			resp.FailedIDs = append(resp.FailedIDs, convID)
			continue
		}
		content := src.Content
		extra := src.Extra
		if src.MsgType == model.MsgText {
			content = fmt.Sprintf("[转发消息]\n%s", src.Content)
		}
		clientID := fmt.Sprintf("fwd_%d_%d_%d", src.ID, convID, time.Now().UnixNano())
		msg := &model.Message{
			ConversationID: convID, SenderID: me.ID, ClientMsgID: clientID,
			MsgType: src.MsgType, Content: content, Extra: extra, Status: model.MsgStatusNormal,
		}
		saved, created, err := s.chats.SendMessage(ctx, msg)
		if err != nil {
			resp.FailedIDs = append(resp.FailedIDs, convID)
			continue
		}
		if created && (src.MsgType == model.MsgImage || src.MsgType == model.MsgFile || src.MsgType == model.MsgVoice) {
			_ = s.chats.IncrFileRef(ctx, src.Content)
		}
		item := s.messageItem(saved, s.userMap(ctx, []uint64{saved.SenderID}))
		resp.Messages = append(resp.Messages, item)
		resp.SuccessCount++
		if created {
			s.pushToMembers(ctx, convID, "message.new", map[string]any{
				"message": item, "conversationId": convID,
			}, "")
		}
	}
	return resp, nil
}

// SortConversationIDs 内部工具：按 id 稳定排序，便于测试断言。
func SortConversationIDs(ids []uint64) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}
