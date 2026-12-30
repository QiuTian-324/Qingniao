package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"im/server/internal/config"
	"im/server/internal/dto"
	"im/server/internal/model"
	"im/server/internal/pkg/ark"
	"im/server/internal/pkg/errcode"
	"im/server/internal/repository"
)

const (
	aiSystemPrompt = "你是「青鸟 AI」，青鸟（Halcyon）办公即时通讯软件内置的智能助手。" +
		"请用简体中文回答（用户使用其他语言时跟随用户语言），回答准确、清晰、简洁，适当使用 Markdown 排版（标题、列表、代码块、表格）。" +
		"不确定的信息要明确说明，不要编造。"
	aiModelCacheTTL   = 10 * time.Minute
	aiImageGenTimeout = 180 * time.Second
	aiDefaultTitle    = "新对话"
	aiMaxTitleRunes   = 24
	aiMaxAttachImages = 4
	aiMaxImageBytes   = 8 << 20
)

var aiImageSizes = map[string]bool{
	"1024x1024": true, // 1:1
	"1280x720":  true, // 16:9
	"720x1280":  true, // 9:16
	"2048x2048": true, // 2K 方图
}

// AIService AI 助手：会话管理 + 火山方舟流式对话 + 文生图。
type AIService struct {
	repo  *repository.AIRepo
	files *FileService
	ark   *ark.Client
	log   *slog.Logger

	defaultModel string
	maxTokens    int
	historyLimit int

	modelMu   sync.Mutex
	catalog   *dto.AIModelListResp
	catalogAt time.Time
}

func NewAIService(repo *repository.AIRepo, files *FileService, cfg config.AIConfig, log *slog.Logger) *AIService {
	return &AIService{
		repo:         repo,
		files:        files,
		ark:          ark.New(cfg.BaseURL, cfg.APIKey),
		log:          log,
		defaultModel: cfg.DefaultModel,
		maxTokens:    cfg.MaxTokens,
		historyLimit: cfg.HistoryLimit,
	}
}

func (s *AIService) ensureEnabled() error {
	if !s.ark.Enabled() {
		return errcode.ErrAIDisabled
	}
	return nil
}

// ---------- 模型目录 ----------

// Models 返回可用模型（10 分钟内存缓存）。刷新失败时回退到旧缓存。
func (s *AIService) Models(ctx context.Context) (*dto.AIModelListResp, error) {
	s.modelMu.Lock()
	defer s.modelMu.Unlock()

	if s.catalog != nil && time.Since(s.catalogAt) < aiModelCacheTTL {
		return s.catalog, nil
	}
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	mctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	raw, err := s.ark.ListModels(mctx)
	if err != nil {
		if s.catalog != nil {
			s.log.Warn("refresh ark models failed, use stale cache", "err", err)
			return s.catalog, nil
		}
		s.log.Error("list ark models failed", "err", err)
		return nil, mapArkError(err)
	}
	cat := s.buildCatalog(raw)
	s.catalog = cat
	s.catalogAt = time.Now()
	return cat, nil
}

func (s *AIService) buildCatalog(raw []ark.Model) *dto.AIModelListResp {
	// 同一短名有多个日期版本时，取最新创建的版本
	latest := map[string]ark.Model{}
	for _, m := range raw {
		m.ID = strings.TrimSpace(m.ID)
		if m.ID == "" {
			continue
		}
		if m.Status != "" && m.Status != "Published" {
			continue
		}
		if m.Name == "" {
			m.Name = m.ID
		}
		if prev, ok := latest[m.Name]; !ok || m.Created > prev.Created {
			latest[m.Name] = m
		}
	}

	items := make([]dto.AIModelItem, 0, len(latest))
	for _, m := range latest {
		cat := classifyModel(m)
		if cat == "" {
			continue
		}
		items = append(items, dto.AIModelItem{
			ID:       m.ID,
			Name:     m.Name,
			Label:    prettyModelName(m.Name),
			Category: cat,
			Vision:   containsStr(m.Inputs, "image"),
			Thinking: m.Thinking,
		})
	}

	order := map[string]int{"chat": 0, "image": 1, "video": 2, "3d": 3, "other": 4}
	sort.SliceStable(items, func(i, j int) bool {
		if order[items[i].Category] != order[items[j].Category] {
			return order[items[i].Category] < order[items[j].Category]
		}
		di := strings.HasPrefix(strings.ToLower(items[i].Name), "doubao")
		dj := strings.HasPrefix(strings.ToLower(items[j].Name), "doubao")
		if di != dj {
			return di
		}
		return items[i].Name < items[j].Name
	})

	resp := &dto.AIModelListResp{Models: items}
	// 默认对话模型：配置项（支持写版本 ID 或短名）
	for i := range items {
		if items[i].Category != "chat" {
			continue
		}
		if resp.DefaultChatModel == "" {
			resp.DefaultChatModel = items[i].ID
		}
		if s.defaultModel != "" && (items[i].ID == s.defaultModel || items[i].Name == s.defaultModel) {
			resp.DefaultChatModel = items[i].ID
		}
	}
	// 默认生图模型：优先 Seedream 5.0 Flash，其次任意 seedream
	for i := range items {
		if items[i].Category != "image" {
			continue
		}
		if resp.DefaultImageModel == "" {
			resp.DefaultImageModel = items[i].ID
		}
		if lower := strings.ToLower(items[i].Name); strings.Contains(lower, "seedream-5-0-flash") {
			resp.DefaultImageModel = items[i].ID
			break
		}
		if strings.Contains(strings.ToLower(items[i].Name), "seedream") && !strings.Contains(strings.ToLower(resp.DefaultImageModel), "seedream") {
			resp.DefaultImageModel = items[i].ID
		}
	}
	for i := range items {
		items[i].Default = items[i].ID == resp.DefaultChatModel || items[i].ID == resp.DefaultImageModel
	}
	// 默认模型排到各组最前（稳定排序，其余保持原相对顺序）
	sort.SliceStable(items, func(i, j int) bool { return items[i].Default && !items[j].Default })
	return resp
}

func classifyModel(m ark.Model) string {
	d := strings.ToLower(strings.TrimSpace(m.Domain))
	if d == "audio" || d == "embedding" || d == "router" {
		return ""
	}
	hasOut := func(v string) bool {
		for _, o := range m.Outputs {
			if strings.EqualFold(o, v) {
				return true
			}
		}
		return false
	}
	switch {
	case hasOut("image") || d == "imagegeneration":
		return "image"
	case hasOut("video") || d == "videogeneration":
		return "video"
	case hasOut("3d") || d == "3dgeneration":
		return "3d"
	case d == "llm" || d == "vlm" || hasOut("text"):
		return "chat"
	}
	return ""
}

var modelBrandNames = map[string]string{
	"doubao": "Doubao", "deepseek": "DeepSeek", "glm": "GLM", "kimi": "Kimi", "qwen": "Qwen",
	"seedream": "Seedream", "seedance": "Seedance", "seed": "Seed", "coze": "Coze",
	"pro": "Pro", "lite": "Lite", "mini": "Mini", "flash": "Flash", "turbo": "Turbo",
	"max": "Max", "economy": "Economy", "ga": "GA", "audio": "Audio",
}

// prettyModelName 把 doubao-seed-2-1-lite 变成展示名 Doubao Seed 2.1 Lite。
func prettyModelName(name string) string {
	parts := strings.Split(name, "-")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		if isAllDigits(p) {
			if len(out) > 0 && strings.ContainsAny(out[len(out)-1], "0123456789") {
				out[len(out)-1] += "." + p
				continue
			}
			out = append(out, p)
			continue
		}
		if v, ok := modelBrandNames[strings.ToLower(p)]; ok {
			out = append(out, v)
			continue
		}
		r := []rune(p)
		r[0] = []rune(strings.ToUpper(string(r[0])))[0]
		out = append(out, string(r))
	}
	return strings.Join(out, " ")
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if strings.EqualFold(strings.TrimSpace(s), v) {
			return true
		}
	}
	return false
}

func (s *AIService) findModel(ctx context.Context, id string) (*dto.AIModelItem, error) {
	cat, err := s.Models(ctx)
	if err != nil {
		return nil, err
	}
	for i := range cat.Models {
		if cat.Models[i].ID == id {
			return &cat.Models[i], nil
		}
	}
	return nil, errcode.ErrAIModelNotFound.WithMsg("模型不存在或未开通：" + id)
}

// ---------- 会话管理 ----------

func toAIConvItem(c *model.AIConversation) dto.AIConversationItem {
	return dto.AIConversationItem{
		ID:            c.ID,
		Title:         c.Title,
		Model:         c.Model,
		LastMessageAt: c.LastMessageAt,
		CreatedAt:     c.CreatedAt,
	}
}

func parseAIImages(raw string) []dto.AIImageItem {
	out := []dto.AIImageItem{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []dto.AIImageItem{}
	}
	if out == nil {
		return []dto.AIImageItem{}
	}
	return out
}

func toAIMsgItem(m *model.AIMessage) dto.AIMessageItem {
	return dto.AIMessageItem{
		ID:             m.ID,
		ConversationID: m.ConversationID,
		Role:           m.Role,
		Kind:           m.Kind,
		Content:        m.Content,
		Reasoning:      m.Reasoning,
		Model:          m.Model,
		Images:         parseAIImages(m.Images),
		Status:         m.Status,
		CreatedAt:      m.CreatedAt,
	}
}

func (s *AIService) loadConv(ctx context.Context, user CurrentUser, id uint64) (*model.AIConversation, error) {
	c, err := s.repo.GetConversation(ctx, user.ID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.ErrAIConvNotFound
		}
		s.log.Error("load ai conversation failed", "err", err)
		return nil, errcode.ErrInternal
	}
	return c, nil
}

func (s *AIService) ListConversations(ctx context.Context, user CurrentUser) (*dto.AIConversationListResp, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListConversations(ctx, user.ID, 200)
	if err != nil {
		s.log.Error("list ai conversations failed", "err", err)
		return nil, errcode.ErrInternal
	}
	items := make([]dto.AIConversationItem, 0, len(rows))
	for i := range rows {
		items = append(items, toAIConvItem(&rows[i]))
	}
	return &dto.AIConversationListResp{List: items}, nil
}

func (s *AIService) GetConversation(ctx context.Context, user CurrentUser, id uint64) (*dto.AIConversationDetail, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	conv, err := s.loadConv(ctx, user, id)
	if err != nil {
		return nil, err
	}
	msgs, err := s.repo.ListMessages(ctx, id, 500)
	if err != nil {
		s.log.Error("list ai messages failed", "err", err)
		return nil, errcode.ErrInternal
	}
	items := make([]dto.AIMessageItem, 0, len(msgs))
	for i := range msgs {
		// 失败且无内容的消息不展示
		if msgs[i].Status == model.AIStatusError && msgs[i].Content == "" && len(parseAIImages(msgs[i].Images)) == 0 {
			continue
		}
		items = append(items, toAIMsgItem(&msgs[i]))
	}
	return &dto.AIConversationDetail{Conversation: toAIConvItem(conv), Messages: items}, nil
}

func (s *AIService) UpdateConversation(ctx context.Context, user CurrentUser, id uint64, req *dto.UpdateAIConversationReq) (*dto.AIConversationItem, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	conv, err := s.loadConv(ctx, user, id)
	if err != nil {
		return nil, err
	}
	fields := map[string]any{}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, errcode.ErrParam.WithMsg("标题不能为空")
		}
		if utf8.RuneCountInString(title) > 60 {
			return nil, errcode.ErrParam.WithMsg("标题不能超过 60 个字符")
		}
		fields["title"] = title
		conv.Title = title
	}
	if req.Model != nil {
		modelID := strings.TrimSpace(*req.Model)
		if modelID == "" {
			return nil, errcode.ErrParam.WithMsg("模型不能为空")
		}
		if _, err := s.findModel(ctx, modelID); err != nil {
			return nil, err
		}
		fields["model"] = modelID
		conv.Model = modelID
	}
	if len(fields) > 0 {
		if err := s.repo.UpdateConversation(ctx, conv.ID, fields); err != nil {
			s.log.Error("update ai conversation failed", "err", err)
			return nil, errcode.ErrInternal
		}
	}
	item := toAIConvItem(conv)
	return &item, nil
}

func (s *AIService) DeleteConversation(ctx context.Context, user CurrentUser, id uint64) error {
	if err := s.ensureEnabled(); err != nil {
		return err
	}
	if _, err := s.loadConv(ctx, user, id); err != nil {
		return err
	}
	// 释放会话内图片引用
	if msgs, err := s.repo.ListMessages(ctx, id, 0); err == nil {
		for i := range msgs {
			for _, img := range parseAIImages(msgs[i].Images) {
				s.files.Release(ctx, img.Hash)
			}
		}
	}
	if err := s.repo.DeleteConversation(ctx, user.ID, id); err != nil {
		s.log.Error("delete ai conversation failed", "err", err)
		return errcode.ErrInternal
	}
	return nil
}

// ---------- 对话 ----------

func (s *AIService) resolveImages(ctx context.Context, hashes []string) ([]dto.AIImageItem, []string, error) {
	items := make([]dto.AIImageItem, 0, len(hashes))
	seen := map[string]bool{}
	valid := make([]string, 0, len(hashes))
	for _, raw := range hashes {
		h := strings.ToLower(strings.TrimSpace(raw))
		if h == "" || seen[h] {
			continue
		}
		if len(h) != 64 {
			return nil, nil, errcode.ErrParam.WithMsg("图片哈希格式不正确")
		}
		seen[h] = true
		f, _, err := s.files.Resolve(ctx, h, false)
		if err != nil {
			return nil, nil, errcode.ErrParam.WithMsg("图片不存在或已失效")
		}
		if f.Kind != model.FileKindImage {
			return nil, nil, errcode.ErrFileTypeBad
		}
		if len(items) >= aiMaxAttachImages {
			return nil, nil, errcode.ErrParam.WithMsg("一次最多附带 4 张图片")
		}
		item := dto.AIImageItem{Hash: f.Hash, URL: "/api/v1/files/" + f.Hash, Width: f.Width, Height: f.Height}
		if f.ThumbPath != "" {
			item.ThumbURL = "/api/v1/files/" + f.Hash + "/thumb"
		}
		items = append(items, item)
		valid = append(valid, h)
	}
	return items, valid, nil
}

func (s *AIService) imageDataURL(ctx context.Context, hash string) (string, bool) {
	f, path, err := s.files.Resolve(ctx, hash, false)
	if err != nil {
		return "", false
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() > aiMaxImageBytes {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	mime := f.Mime
	if mime == "" {
		mime = "image/jpeg"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), true
}

func trailingAssistant(history []model.AIMessage) []model.AIMessage {
	i := len(history)
	for i > 0 && history[i-1].Role == model.AIRoleAssistant {
		i--
	}
	return history[i:]
}

// Chat 发送消息并流式返回。事件通过 emit 推送；返回非 nil 表示流尚未开始就失败。
func (s *AIService) Chat(ctx context.Context, user CurrentUser, req *dto.CreateAIChatReq, emit func(dto.AIChatEvent) error) error {
	if err := s.ensureEnabled(); err != nil {
		return err
	}
	content := strings.TrimSpace(req.Content)
	hashes := req.ImageHashes
	if !req.Regenerate && content == "" && len(hashes) == 0 {
		return errcode.ErrAIBadInput
	}
	if utf8.RuneCountInString(content) > 8000 {
		return errcode.ErrParam.WithMsg("单条消息不能超过 8000 字")
	}

	var conv *model.AIConversation
	if req.ConversationID > 0 {
		c, err := s.loadConv(ctx, user, req.ConversationID)
		if err != nil {
			return err
		}
		conv = c
	}

	modelID := strings.TrimSpace(req.Model)
	if modelID == "" {
		if conv != nil && conv.Model != "" {
			modelID = conv.Model
		} else {
			modelID = s.defaultModel
		}
	}
	mi, err := s.findModel(ctx, modelID)
	if err != nil {
		return err
	}
	if mi.Category != "chat" {
		return errcode.ErrAIModelNotFound.WithMsg("该模型不支持对话")
	}

	if conv == nil {
		conv = &model.AIConversation{UserID: user.ID, Title: aiDefaultTitle, Model: modelID, LastMessageAt: time.Now()}
		if err := s.repo.CreateConversation(ctx, conv); err != nil {
			s.log.Error("create ai conversation failed", "err", err)
			return errcode.ErrInternal
		}
	} else if conv.Model != modelID {
		if err := s.repo.UpdateConversation(ctx, conv.ID, map[string]any{"model": modelID}); err != nil {
			s.log.Warn("update ai conversation model failed", "err", err)
		}
		conv.Model = modelID
	}

	history, err := s.repo.ListMessages(ctx, conv.ID, 0)
	if err != nil {
		s.log.Error("list ai messages failed", "err", err)
		return errcode.ErrInternal
	}

	var userMsg *model.AIMessage
	if req.Regenerate {
		// 删除末尾的助手消息，并释放其中生成图的引用
		for _, m := range trailingAssistant(history) {
			for _, img := range parseAIImages(m.Images) {
				s.files.Release(ctx, img.Hash)
			}
		}
		if _, err := s.repo.DeleteTrailingAssistant(ctx, conv.ID); err != nil {
			s.log.Error("delete trailing assistant failed", "err", err)
			return errcode.ErrInternal
		}
		if history, err = s.repo.ListMessages(ctx, conv.ID, 0); err != nil {
			return errcode.ErrInternal
		}
		if len(history) == 0 || history[len(history)-1].Role != model.AIRoleUser {
			return errcode.ErrAIBadInput.WithMsg("当前没有可重新生成的消息")
		}
	} else {
		imgs, validHashes, err := s.resolveImages(ctx, hashes)
		if err != nil {
			return err
		}
		imgJSON, _ := json.Marshal(imgs)
		userMsg = &model.AIMessage{
			ConversationID: conv.ID, UserID: user.ID,
			Role: model.AIRoleUser, Kind: model.AIKindText, Content: content,
			Images: string(imgJSON), Status: model.AIStatusOK,
		}
		if err := s.repo.CreateMessage(ctx, userMsg); err != nil {
			s.log.Error("create ai user message failed", "err", err)
			return errcode.ErrInternal
		}
		for _, h := range validHashes {
			s.files.Retain(ctx, h)
		}
		history = append(history, *userMsg)
	}

	// 首个事件：会话信息（新会话时把 ID 告诉前端）
	if err := emit(dto.AIChatEvent{Type: "conversation", ConversationID: conv.ID, Title: conv.Title, Model: modelID}); err != nil {
		return nil
	}
	if userMsg != nil {
		item := toAIMsgItem(userMsg)
		if err := emit(dto.AIChatEvent{Type: "user_message", Message: &item}); err != nil {
			return nil
		}
	}

	arkMsgs := s.buildArkMessages(ctx, history, mi.Vision)

	thinking := ""
	if req.Thinking != nil && mi.Thinking {
		if *req.Thinking {
			thinking = "enabled"
		} else {
			thinking = "disabled"
		}
	}

	ch, err := s.ark.ChatStream(ctx, ark.ChatRequest{
		Model: modelID, Messages: arkMsgs, MaxTokens: s.maxTokens, Thinking: thinking,
	})
	if err != nil {
		s.log.Error("ark chat stream failed", "model", modelID, "err", err)
		return mapArkError(err)
	}

	var contentBuf, reasonBuf strings.Builder
	var usage *ark.Usage
	streamErr := ""
	aborted := false
	for ck := range ch {
		if ck.Err != nil {
			if ctx.Err() == nil {
				streamErr = truncateRunes(upstreamDetail(ck.Err), 200)
				s.log.Error("ark stream interrupted", "err", ck.Err)
			}
			break
		}
		if ck.Usage != nil {
			usage = ck.Usage
		}
		if ck.Reasoning != "" {
			reasonBuf.WriteString(ck.Reasoning)
			if err := emit(dto.AIChatEvent{Type: "reasoning", Delta: ck.Reasoning}); err != nil {
				aborted = true
				break
			}
		}
		if ck.Content != "" {
			contentBuf.WriteString(ck.Content)
			if err := emit(dto.AIChatEvent{Type: "content", Delta: ck.Content}); err != nil {
				aborted = true
				break
			}
		}
	}
	if ctx.Err() != nil {
		aborted = true
	}

	reply := contentBuf.String()
	reasoning := reasonBuf.String()

	// 落库用独立 context：客户端断开时也要把已生成的部分保存下来
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	if streamErr != "" && reply == "" && reasoning == "" {
		// 没有任何产出：不落空消息，直接告知前端
		_ = emit(dto.AIChatEvent{Type: "error", Error: "AI 服务连接中断：" + streamErr})
		return nil
	}

	status := model.AIStatusOK
	if aborted || streamErr != "" {
		status = model.AIStatusPartial
	}
	am := &model.AIMessage{
		ConversationID: conv.ID, UserID: user.ID,
		Role: model.AIRoleAssistant, Kind: model.AIKindText,
		Content: reply, Reasoning: reasoning, Model: modelID,
		Images: "[]", Status: status,
	}
	if usage != nil {
		am.PromptTokens = usage.PromptTokens
		am.CompletionTokens = usage.CompletionTokens
	}
	if err := s.repo.CreateMessage(saveCtx, am); err != nil {
		s.log.Error("save ai assistant message failed", "err", err)
	} else {
		s.autoTitle(saveCtx, conv, content, history)
	}

	if streamErr != "" {
		_ = emit(dto.AIChatEvent{Type: "error", Error: "AI 服务连接中断：" + streamErr})
		return nil
	}
	if aborted {
		return nil
	}

	item := toAIMsgItem(am)
	ev := dto.AIChatEvent{Type: "done", ConversationID: conv.ID, Title: conv.Title, Model: modelID, Message: &item}
	if usage != nil {
		ev.Usage = &dto.AIUsage{PromptTokens: usage.PromptTokens, CompletionTokens: usage.CompletionTokens}
	}
	_ = emit(ev)
	return nil
}

// autoTitle 首次对话时用用户提问生成标题，并刷新会话的最后消息时间。
func (s *AIService) autoTitle(ctx context.Context, conv *model.AIConversation, assistantContent string, history []model.AIMessage) {
	fields := map[string]any{"last_message_at": time.Now()}
	if conv.Title == "" || conv.Title == aiDefaultTitle {
		title := aiDefaultTitle
		for i := len(history) - 1; i >= 0; i-- {
			if history[i].Role == model.AIRoleUser && strings.TrimSpace(history[i].Content) != "" {
				title = aiTitleFrom(history[i].Content)
				break
			}
		}
		if title != aiDefaultTitle {
			fields["title"] = title
			conv.Title = title
		}
	}
	if err := s.repo.UpdateConversation(ctx, conv.ID, fields); err != nil {
		s.log.Warn("update ai conversation failed", "err", err)
	}
}

func (s *AIService) buildArkMessages(ctx context.Context, history []model.AIMessage, vision bool) []ark.Message {
	msgs := make([]ark.Message, 0, s.historyLimit+2)
	msgs = append(msgs, ark.Message{Role: "system", Content: aiSystemPrompt})

	window := history
	if s.historyLimit > 0 && len(window) > s.historyLimit {
		window = window[len(window)-s.historyLimit:]
	}
	for len(window) > 0 && window[0].Role != model.AIRoleUser {
		window = window[1:]
	}

	for _, m := range window {
		if m.Status == model.AIStatusError {
			continue
		}
		text := m.Content
		if m.Role == model.AIRoleAssistant {
			if m.Kind == model.AIKindImage {
				continue // 生图结果不进入对话上下文
			}
			if strings.TrimSpace(text) == "" {
				continue
			}
			msgs = append(msgs, ark.Message{Role: "assistant", Content: text})
			continue
		}
		// user
		imgs := parseAIImages(m.Images)
		if len(imgs) > 0 && vision {
			parts := make([]ark.ContentPart, 0, len(imgs)+1)
			if strings.TrimSpace(text) != "" {
				parts = append(parts, ark.ContentPart{Type: "text", Text: text})
			}
			for _, img := range imgs {
				if dataURL, ok := s.imageDataURL(ctx, img.Hash); ok {
					parts = append(parts, ark.ContentPart{Type: "image_url", ImageURL: &ark.ImageURL{URL: dataURL}})
				}
			}
			if len(parts) == 0 {
				continue
			}
			msgs = append(msgs, ark.Message{Role: "user", Content: parts})
			continue
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		msgs = append(msgs, ark.Message{Role: "user", Content: text})
	}
	return msgs
}

// ---------- 文生图 ----------

func (s *AIService) GenerateImage(ctx context.Context, user CurrentUser, req *dto.GenerateAIImageReq) (*dto.GenerateAIImageResp, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, errcode.ErrAIBadInput
	}
	if utf8.RuneCountInString(prompt) > 1000 {
		return nil, errcode.ErrParam.WithMsg("画面描述不能超过 1000 字")
	}

	modelID := strings.TrimSpace(req.Model)
	if modelID == "" {
		if cat, err := s.Models(ctx); err == nil {
			modelID = cat.DefaultImageModel
		}
	}
	mi, err := s.findModel(ctx, modelID)
	if err != nil {
		return nil, err
	}
	if mi.Category != "image" {
		return nil, errcode.ErrAIModelNotFound.WithMsg("该模型不支持图片生成")
	}
	size := strings.TrimSpace(req.Size)
	if size == "" {
		size = "1024x1024"
	}
	if !aiImageSizes[size] {
		return nil, errcode.ErrAIBadSize
	}

	var conv *model.AIConversation
	if req.ConversationID > 0 {
		c, err := s.loadConv(ctx, user, req.ConversationID)
		if err != nil {
			return nil, err
		}
		conv = c
	}

	// 先生成，成功后再落库，避免失败时留下空会话/孤立提问
	imgCtx, cancel := context.WithTimeout(ctx, aiImageGenTimeout)
	defer cancel()
	results, err := s.ark.GenerateImage(imgCtx, ark.ImageRequest{Model: modelID, Prompt: prompt, Size: size})
	if err != nil {
		s.log.Error("ark generate image failed", "model", modelID, "err", err)
		return nil, mapArkError(err)
	}
	items := make([]dto.AIImageItem, 0, len(results))
	for _, r := range results {
		if strings.TrimSpace(r.B64) == "" {
			continue
		}
		data, derr := base64.StdEncoding.DecodeString(r.B64)
		if derr != nil || len(data) == 0 {
			s.log.Error("decode generated image failed", "err", derr)
			continue
		}
		fi, ferr := s.files.SaveBytes(ctx, data, "")
		if ferr != nil {
			s.log.Error("save generated image failed", "err", ferr)
			continue
		}
		items = append(items, dto.AIImageItem{
			Hash: fi.Hash, URL: fi.URL, ThumbURL: fi.ThumbURL, Width: fi.Width, Height: fi.Height,
		})
	}
	if len(items) == 0 {
		return nil, errcode.ErrAIUpstream.WithMsg("图片生成失败，请稍后重试")
	}

	if conv == nil {
		conv = &model.AIConversation{UserID: user.ID, Title: aiDefaultTitle, Model: modelID, LastMessageAt: time.Now()}
		if err := s.repo.CreateConversation(ctx, conv); err != nil {
			s.log.Error("create ai conversation failed", "err", err)
			return nil, errcode.ErrInternal
		}
	} else if conv.Model != modelID {
		if err := s.repo.UpdateConversation(ctx, conv.ID, map[string]any{"model": modelID}); err != nil {
			s.log.Warn("update ai conversation model failed", "err", err)
		}
		conv.Model = modelID
	}

	um := &model.AIMessage{
		ConversationID: conv.ID, UserID: user.ID,
		Role: model.AIRoleUser, Kind: model.AIKindText, Content: prompt,
		Images: "[]", Status: model.AIStatusOK,
	}
	if err := s.repo.CreateMessage(ctx, um); err != nil {
		s.log.Error("create ai user message failed", "err", err)
		return nil, errcode.ErrInternal
	}
	imgsJSON, _ := json.Marshal(items)
	am := &model.AIMessage{
		ConversationID: conv.ID, UserID: user.ID,
		Role: model.AIRoleAssistant, Kind: model.AIKindImage, Content: "",
		Model: modelID, Images: string(imgsJSON), Status: model.AIStatusOK,
	}
	if err := s.repo.CreateMessage(ctx, am); err != nil {
		s.log.Error("create ai assistant message failed", "err", err)
		return nil, errcode.ErrInternal
	}
	for _, it := range items {
		s.files.Retain(ctx, it.Hash)
	}

	fields := map[string]any{"last_message_at": time.Now()}
	if conv.Title == "" || conv.Title == aiDefaultTitle {
		conv.Title = aiTitleFrom(prompt)
		fields["title"] = conv.Title
	}
	if err := s.repo.UpdateConversation(ctx, conv.ID, fields); err != nil {
		s.log.Warn("update ai conversation failed", "err", err)
	}

	umi := toAIMsgItem(um)
	ami := toAIMsgItem(am)
	return &dto.GenerateAIImageResp{
		ConversationID: conv.ID, Title: conv.Title, Model: modelID,
		UserMessage: &umi, AssistantMessage: &ami,
	}, nil
}

// ---------- 辅助 ----------

func aiTitleFrom(text string) string {
	t := strings.TrimSpace(text)
	t = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ", "**", "", "__", "", "`", "", "#", "").Replace(t)
	t = strings.Join(strings.Fields(t), " ")
	if t == "" {
		return aiDefaultTitle
	}
	r := []rune(t)
	if len(r) > aiMaxTitleRunes {
		return string(r[:aiMaxTitleRunes]) + "…"
	}
	return t
}

func truncateRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

func upstreamDetail(err error) string {
	var ae *ark.APIError
	if errors.As(err, &ae) {
		if ae.Message != "" {
			return ae.Message
		}
		return ae.Error()
	}
	if err == nil {
		return "未知错误"
	}
	return err.Error()
}

// mapArkError 把方舟错误翻译成带业务码的错误。
func mapArkError(err error) *errcode.Error {
	if err == nil {
		return errcode.ErrAIUpstream
	}
	var ae *ark.APIError
	if errors.As(err, &ae) {
		detail := truncateRunes(ae.Message, 160)
		low := strings.ToLower(ae.Code + " " + ae.Message)
		switch {
		case ae.Status == 401 || ae.Status == 403:
			if strings.Contains(low, "overdue") || strings.Contains(low, "balance") || strings.Contains(low, "arrear") {
				return errcode.ErrAIBalance
			}
			return errcode.ErrAIUpstream.WithMsg("AI 服务鉴权失败，请检查 API Key 配置")
		case ae.Status == 429 || strings.Contains(low, "rate limit") || strings.Contains(low, "quota"):
			return errcode.ErrAITooFrequent
		case strings.Contains(low, "overdue") || strings.Contains(low, "accountoverdue"):
			return errcode.ErrAIBalance
		case strings.Contains(low, "modelnotopen") || strings.Contains(low, "not activated the model") || strings.Contains(low, "not open"):
			return errcode.ErrAIModelNotFound.WithMsg("该模型尚未在火山方舟开通，请先在控制台开通服务后再使用")
		case strings.Contains(low, "notfound") || strings.Contains(low, "does not exist") || strings.Contains(low, "not have access"):
			return errcode.ErrAIModelNotFound.WithMsg("模型不可用：" + detail)
		case strings.Contains(low, "sensitive") || strings.Contains(low, "risk") || strings.Contains(low, "content filter"):
			return errcode.ErrAIUpstream.WithMsg("内容被安全策略拦截，请调整后重试")
		case ae.Status == 400 || strings.Contains(low, "invalidparameter"):
			return errcode.ErrAIUpstream.WithMsg("请求参数有误：" + detail)
		default:
			return errcode.ErrAIUpstream.WithMsg("AI 服务返回错误：" + detail)
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errcode.ErrAIUpstream.WithMsg("AI 服务响应超时，请稍后重试")
	}
	if errors.Is(err, context.Canceled) {
		return errcode.ErrAIUpstream.WithMsg("请求已取消")
	}
	return errcode.ErrAIUpstream
}
