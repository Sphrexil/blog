package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/errcode"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"github.com/yourname/hoshizora-blog/internal/service"
	"gorm.io/gorm"
)

// CommentHandler 公开评论路由（读者可见）
type CommentHandler struct {
	svc *service.CommentService
}

func NewCommentHandler(db *gorm.DB) *CommentHandler {
	repo := repository.NewCommentRepo(db)
	return &CommentHandler{svc: service.NewCommentService(repo)}
}

// NewCommentHandlerWithSvc 外部注入 svc
func NewCommentHandlerWithSvc(svc *service.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

func (h *CommentHandler) List(c *gin.Context) {
	articleID, _ := strconv.Atoi(c.Param("id"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	comments, total, err := h.svc.ListByArticle(uint(articleID), page, limit)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": gin.H{"list": comments, "total": total}, "message": "success"})
}

func (h *CommentHandler) Create(c *gin.Context) {
	articleID, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		Nickname string `json:"nickname" binding:"required"`
		Content  string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}
	comment := &model.Comment{
		ArticleID: uint(articleID),
		Nickname:  req.Nickname,
		Content:   req.Content,
		Status:    "pending",
	}
	if err := h.svc.Create(comment); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(201, gin.H{"code": 201, "data": comment, "message": "created"})
}

func (h *CommentHandler) Like(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.IncrLikes(uint(id)); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "ok"})
}

// ─────────────────────────────────────────────────────────
// AdminCommentHandler 后台评论管理（全状态 / 审核 / 删除）
// ─────────────────────────────────────────────────────────

// AdminCommentStore 在 CommentRepo 基础上补充 Admin 方法
type AdminCommentStore interface {
	repository.CommentRepo
	AdminList(db *gorm.DB, page, limit int, statusFilter string) ([]model.Comment, int64, error)
	Approve(db *gorm.DB, id uint) error
	Reject(db *gorm.DB, id uint) error
	DeleteByID(db *gorm.DB, id uint) error
}

type adminCommentStore struct {
	repository.CommentRepo
}

func (s *adminCommentStore) AdminList(db *gorm.DB, page, limit int, statusFilter string) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64
	tx := db.Model(&model.Comment{})
	if statusFilter != "" {
		tx = tx.Where("status = ?", statusFilter)
	}
	tx.Count(&total)
	err := tx.Order("created_at DESC").Offset((page-1)*limit).Limit(limit).Find(&comments).Error
	return comments, total, err
}

func (s *adminCommentStore) Approve(db *gorm.DB, id uint) error {
	return db.Model(&model.Comment{}).Where("id = ?", id).Update("status", "approved").Error
}

func (s *adminCommentStore) DeleteByID(db *gorm.DB, id uint) error {
	return db.Delete(&model.Comment{}, id).Error
}

func (s *adminCommentStore) Reject(db *gorm.DB, id uint) error {
	return db.Model(&model.Comment{}).Where("id = ?", id).Update("status", "rejected").Error
}

// AdminCommentHandler 后台评论控制器
type AdminCommentHandler struct {
	db     *gorm.DB
	admin  AdminCommentStore
}

func NewAdminCommentHandler(db *gorm.DB) *AdminCommentHandler {
	base := repository.NewCommentRepo(db)
	return &AdminCommentHandler{
		db:     db,
		admin:  &adminCommentStore{CommentRepo: base},
	}
}

// ListAdmin 全量评论列表（含 pending）
func (h *AdminCommentHandler) ListAdmin(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	status := c.Query("status")
	comments, total, err := h.admin.AdminList(h.db, page, limit, status)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": gin.H{"list": comments, "total": total}, "message": "success"})
}

// Approve 审核通过评论
func (h *AdminCommentHandler) Approve(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.admin.Approve(h.db, uint(id)); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "approved"})
}

// Delete 删除评论
func (h *AdminCommentHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.admin.DeleteByID(h.db, uint(id)); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "deleted"})
}

// Reject 审核拒绝评论
func (h *AdminCommentHandler) Reject(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.admin.Reject(h.db, uint(id)); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "rejected"})
}
