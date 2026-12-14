package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

type FileHandler struct {
	svc *service.FileService
}

func NewFileHandler(svc *service.FileService) *FileHandler { return &FileHandler{svc: svc} }

// POST /files/check
func (h *FileHandler) Check(c *gin.Context) {
	var req dto.FileCheckReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.Check(c.Request.Context(), &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /files/upload （multipart：file + hash + kind + mime + duration）
func (h *FileHandler) Upload(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, errcode.ErrParam.WithMsg("缺少文件"))
		return
	}
	hash := c.PostForm("hash")
	kind := c.PostForm("kind")
	mime := c.PostForm("mime")
	if mime == "" {
		mime = header.Header.Get("Content-Type")
	}
	duration, _ := strconv.Atoi(c.PostForm("duration"))
	resp, err := h.svc.Upload(c.Request.Context(), hash, mime, kind, duration, header)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /files/:hash
func (h *FileHandler) Download(c *gin.Context) {
	f, path, err := h.svc.Resolve(c.Request.Context(), c.Param("hash"), false)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	c.Header("Content-Type", f.Mime)
	if f.Kind == 2 {
		c.Header("Content-Disposition", "attachment")
	}
	c.File(path)
}

// GET /files/:hash/thumb
func (h *FileHandler) Thumb(c *gin.Context) {
	_, path, err := h.svc.Resolve(c.Request.Context(), c.Param("hash"), true)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	c.Header("Content-Type", "image/jpeg")
	c.File(path)
}
