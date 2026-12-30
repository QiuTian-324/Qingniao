package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"im/server/internal/dto"
	"im/server/internal/model"
	"im/server/internal/pkg/errcode"
	"im/server/internal/repository"
)

const (
	maxImageSize = 10 << 20
	maxVoiceSize = 20 << 20
	maxFileSize  = 100 << 20
)

// FileService 本地文件存储：SHA-256 内容寻址 + 引用计数。
type FileService struct {
	chats *repository.ChatRepo
	root  string
	log   *slog.Logger

	cleanupMu   sync.Mutex
	lastCleanup time.Time
}

func NewFileService(chats *repository.ChatRepo, root string, log *slog.Logger) *FileService {
	return &FileService{chats: chats, root: root, log: log}
}

func (s *FileService) fileItem(f *model.File) dto.FileItem {
	item := dto.FileItem{
		Hash: f.Hash, URL: "/api/v1/files/" + f.Hash, Size: f.Size,
		Mime: f.Mime, Kind: f.Kind, Width: f.Width, Height: f.Height, Duration: f.Duration,
	}
	if f.ThumbPath != "" {
		item.ThumbURL = "/api/v1/files/" + f.Hash + "/thumb"
	}
	return item
}

func (s *FileService) Check(ctx context.Context, req *dto.FileCheckReq) (*dto.FileCheckResp, error) {
	hash := strings.ToLower(strings.TrimSpace(req.Hash))
	f, err := s.chats.GetFileByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.FileCheckResp{Hit: false}, nil
		}
		return nil, errcode.ErrInternal
	}
	if req.Size > 0 && f.Size != req.Size {
		return &dto.FileCheckResp{Hit: false}, nil
	}
	item := s.fileItem(f)
	return &dto.FileCheckResp{Hit: true, File: &item}, nil
}

func normalizeMime(mime string) string {
	if i := strings.IndexByte(mime, ';'); i >= 0 {
		mime = mime[:i]
	}
	return strings.ToLower(strings.TrimSpace(mime))
}

func kindFromMime(mime string) (int8, bool) {
	switch normalizeMime(mime) {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return model.FileKindImage, true
	case "audio/webm", "audio/ogg", "audio/mpeg", "audio/wav", "audio/x-wav", "audio/mp4":
		return model.FileKindVoice, true
	case "application/pdf", "text/plain", "text/csv", "application/zip", "application/x-zip-compressed",
		"application/msword", "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.ms-powerpoint", "application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"application/octet-stream":
		return model.FileKindFile, true
	default:
		return 0, false
	}
}

func extFromMime(mime string) string {
	switch normalizeMime(mime) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "audio/webm":
		return ".webm"
	case "audio/ogg":
		return ".ogg"
	case "audio/mpeg":
		return ".mp3"
	case "audio/wav", "audio/x-wav":
		return ".wav"
	case "audio/mp4":
		return ".m4a"
	case "application/pdf":
		return ".pdf"
	case "text/plain":
		return ".txt"
	case "text/csv":
		return ".csv"
	case "application/zip", "application/x-zip-compressed":
		return ".zip"
	default:
		return ".bin"
	}
}

// Upload 校验哈希后落盘。重复上传返回既有记录，不重复保存。
func (s *FileService) Upload(ctx context.Context, hash, mime, kindHint string, duration int, header *multipart.FileHeader) (*dto.FileItem, error) {
	hash = strings.ToLower(strings.TrimSpace(hash))
	if len(hash) != 64 {
		return nil, errcode.ErrFileHashBad
	}
	mime = normalizeMime(mime)
	kind, ok := kindFromMime(mime)
	if !ok {
		return nil, errcode.ErrFileTypeBad
	}
	if kindHint == "voice" {
		if kind != model.FileKindVoice {
			return nil, errcode.ErrFileTypeBad
		}
	} else if kindHint == "image" && kind != model.FileKindImage {
		return nil, errcode.ErrFileTypeBad
	}
	limit := int64(maxFileSize)
	if kind == model.FileKindImage {
		limit = maxImageSize
	} else if kind == model.FileKindVoice {
		limit = maxVoiceSize
	}
	if header.Size > limit {
		return nil, errcode.ErrFileTooLarge
	}
	if existing, err := s.chats.GetFileByHash(ctx, hash); err == nil {
		item := s.fileItem(existing)
		return &item, nil
	}

	src, err := header.Open()
	if err != nil {
		return nil, errcode.ErrInternal
	}
	defer src.Close()
	data, err := io.ReadAll(io.LimitReader(src, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errcode.ErrFileTooLarge
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != hash {
		return nil, errcode.ErrFileHashBad
	}

	dir := filepath.Join(s.root, "files", hash[:2], hash[2:4])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.log.Error("create file dir failed", "err", err)
		return nil, errcode.ErrInternal
	}
	name := hash + extFromMime(mime)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		s.log.Error("write file failed", "err", err)
		return nil, errcode.ErrInternal
	}

	thumb := ""
	width, height := 0, 0
	if kind == model.FileKindImage {
		if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
			bounds := img.Bounds()
			width, height = bounds.Dx(), bounds.Dy()
			thumbName := hash + "_thumb.jpg"
			if err := writeThumbnail(img, filepath.Join(dir, thumbName), 320); err == nil {
				thumb = filepath.Join("files", hash[:2], hash[2:4], thumbName)
			} else {
				s.log.Warn("make thumbnail failed", "err", err)
			}
		}
	}
	rel := filepath.Join("files", hash[:2], hash[2:4], name)
	f := &model.File{
		Hash: hash, Path: rel, ThumbPath: thumb, Size: int64(len(data)),
		Mime: mime, Kind: kind, Width: width, Height: height, Duration: duration,
	}
	if err := s.chats.CreateFile(ctx, f); err != nil {
		// 并发上传时另一请求已先落库，改用既有记录
		if existing, getErr := s.chats.GetFileByHash(ctx, hash); getErr == nil {
			item := s.fileItem(existing)
			return &item, nil
		}
		s.log.Error("insert file record failed", "err", err)
		return nil, errcode.ErrInternal
	}
	go s.cleanupOnce()
	item := s.fileItem(f)
	return &item, nil
}

// SaveBytes 保存内存中的图片字节（如 AI 生成图），按 SHA-256 去重，返回文件项。
func (s *FileService) SaveBytes(ctx context.Context, data []byte, mime string) (*dto.FileItem, error) {
	if len(data) == 0 {
		return nil, errcode.ErrFileTypeBad
	}
	if mime == "" {
		mime = http.DetectContentType(data)
	}
	mime = normalizeMime(mime)
	kind, ok := kindFromMime(mime)
	if !ok || kind != model.FileKindImage {
		return nil, errcode.ErrFileTypeBad
	}
	if len(data) > maxImageSize {
		return nil, errcode.ErrFileTooLarge
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	if existing, err := s.chats.GetFileByHash(ctx, hash); err == nil {
		item := s.fileItem(existing)
		return &item, nil
	}

	dir := filepath.Join(s.root, "files", hash[:2], hash[2:4])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.log.Error("create file dir failed", "err", err)
		return nil, errcode.ErrInternal
	}
	name := hash + extFromMime(mime)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		s.log.Error("write file failed", "err", err)
		return nil, errcode.ErrInternal
	}

	thumb := ""
	width, height := 0, 0
	if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		bounds := img.Bounds()
		width, height = bounds.Dx(), bounds.Dy()
		thumbName := hash + "_thumb.jpg"
		if err := writeThumbnail(img, filepath.Join(dir, thumbName), 320); err == nil {
			thumb = filepath.Join("files", hash[:2], hash[2:4], thumbName)
		} else {
			s.log.Warn("make thumbnail failed", "err", err)
		}
	}
	rel := filepath.Join("files", hash[:2], hash[2:4], name)
	f := &model.File{
		Hash: hash, Path: rel, ThumbPath: thumb, Size: int64(len(data)),
		Mime: mime, Kind: kind, Width: width, Height: height,
	}
	if err := s.chats.CreateFile(ctx, f); err != nil {
		if existing, getErr := s.chats.GetFileByHash(ctx, hash); getErr == nil {
			item := s.fileItem(existing)
			return &item, nil
		}
		s.log.Error("insert file record failed", "err", err)
		return nil, errcode.ErrInternal
	}
	go s.cleanupOnce()
	item := s.fileItem(f)
	return &item, nil
}

// Retain / Release 维护文件引用计数，供消息保存/删除时调用，避免被清理任务误删。
func (s *FileService) Retain(ctx context.Context, hash string) {
	if strings.TrimSpace(hash) == "" {
		return
	}
	_ = s.chats.IncrFileRef(ctx, strings.ToLower(strings.TrimSpace(hash)))
}

func (s *FileService) Release(ctx context.Context, hash string) {
	if strings.TrimSpace(hash) == "" {
		return
	}
	_ = s.chats.DecrFileRef(ctx, strings.ToLower(strings.TrimSpace(hash)))
}

// Resolve 返回文件磁盘路径与记录，thumb=true 优先返回缩略图。
func (s *FileService) Resolve(ctx context.Context, hash string, thumb bool) (*model.File, string, error) {
	hash = strings.ToLower(strings.TrimSpace(hash))
	f, err := s.chats.GetFileByHash(ctx, hash)
	if err != nil {
		return nil, "", errcode.ErrNotFound
	}
	rel := f.Path
	if thumb && f.ThumbPath != "" {
		rel = f.ThumbPath
	}
	if strings.Contains(rel, "..") || filepath.IsAbs(rel) {
		return nil, "", errcode.ErrNotFound
	}
	return f, filepath.Join(s.root, rel), nil
}

func writeThumbnail(img image.Image, target string, maxSide int) error {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid image size")
	}
	scale := float64(maxSide) / float64(max(w, h))
	if scale < 1 {
		w = int(float64(w) * scale)
		h = int(float64(h) * scale)
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy := b.Min.Y + y*img.Bounds().Dy()/h
		for x := 0; x < w; x++ {
			sx := b.Min.X + x*img.Bounds().Dx()/w
			out.Set(x, y, img.At(sx, sy))
		}
	}
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	defer f.Close()
	return jpeg.Encode(f, out, &jpeg.Options{Quality: 78})
}

// cleanupOnce 清理长时间无人引用的文件，避免并发引用竞态。
func (s *FileService) cleanupOnce() {
	s.cleanupMu.Lock()
	defer s.cleanupMu.Unlock()
	if time.Since(s.lastCleanup) < time.Hour {
		return
	}
	s.lastCleanup = time.Now()
	ctx := context.Background()
	files, err := s.chats.ListOrphanFiles(ctx, time.Now().Add(-time.Hour), 200)
	if err != nil {
		return
	}
	for _, f := range files {
		_ = os.Remove(filepath.Join(s.root, f.Path))
		if f.ThumbPath != "" {
			_ = os.Remove(filepath.Join(s.root, f.ThumbPath))
		}
		_ = s.chats.DeleteFile(ctx, f.ID)
	}
}
