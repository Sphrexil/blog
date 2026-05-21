package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/errcode"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"github.com/yourname/hoshizora-blog/internal/service"
	"gorm.io/gorm"
)

// MediaHandler 媒体库 CRUD
type MediaHandler struct {
	db       *gorm.DB
	mediaSvc *service.MediaService
}

func NewMediaHandler(db *gorm.DB) *MediaHandler {
	repo := repository.NewMediaRepo(db)
	return &MediaHandler{
		db:       db,
		mediaSvc: service.NewMediaService(repo),
	}
}

// Upload 处理 multipart 文件上传
func (h *MediaHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": errcode.BadRequest})
		return
	}

	// 确保上传目录存在
	uploadDir := "./web/uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.MediaSaveFailed})
		return
	}

	// 生成唯一文件名：原扩展名 + 时间戳 避免覆盖
	ext := strings.ToLower(filepath.Ext(file.Filename))
	base := strings.TrimSuffix(file.Filename, ext)
	safeBase := strings.ReplaceAll(base, " ", "_")
	uniqueName := fmt.Sprintf("%s_%d%s", safeBase, time.Now().UnixNano(), ext)
	path := filepath.Join(uploadDir, uniqueName)

	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.MediaSaveFailed})
		return
	}

	userID, _ := strconv.Atoi(c.GetString("user_id"))
	uid := uint(userID)
	m := &model.Media{
		Filename:   uniqueName,
		URL:        "/uploads/" + uniqueName,
		MimeType:   file.Header.Get("Content-Type"),
		Size:       file.Size,
		UploadedBy: &uid,
	}
	if err := h.mediaSvc.Create(m); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(201, gin.H{"code": 201, "data": m, "message": "uploaded"})
}

func (h *MediaHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	var userID *uint // admin 可传 uploaded_by 过滤
	if uidStr := c.Query("uploaded_by"); uidStr != "" {
		if uid, err := strconv.Atoi(uidStr); err == nil {
			u := uint(uid)
			userID = &u
		}
	}
	items, total, err := h.mediaSvc.List(userID, page, limit)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": gin.H{"list": items, "total": total}, "message": "success"})
}

func (h *MediaHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.mediaSvc.Delete(uint(id)); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.MediaDeleteFail})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "deleted"})
}
