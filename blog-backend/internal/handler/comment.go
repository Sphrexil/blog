package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/errcode"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"github.com/yourname/hoshizora-blog/internal/service"
	"gorm.io/gorm"
)

// ─────────────────────────────────────────────────────────
// CommentHandler 公开评论路由（读者可见）
// ─────────────────────────────────────────────────────────

// CommentHandler 公开评论路由（读者可见）
type CommentHandler struct {
	svc *service.CommentService
	db  *gorm.DB
}

func NewCommentHandler(db *gorm.DB) *CommentHandler {
	repo := repository.NewCommentRepo(db)
	return &CommentHandler{svc: service.NewCommentService(repo), db: db}
}

// NewCommentHandlerWithSvc 外部注入 svc（db 用于评论创建后 avatar_url 填充）
func NewCommentHandlerWithSvc(svc *service.CommentService, db *gorm.DB) *CommentHandler {
	return &CommentHandler{svc: svc, db: db}
}

func (h *CommentHandler) List(c *gin.Context) {
	articleID, _ := strconv.Atoi(c.Param("id"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	// 公开接口：只返回已通过审核的评论
	sortBy := c.DefaultQuery("sortBy", "time")    // "time" | "likes"
	sortOrder := c.DefaultQuery("sortOrder", "desc") // "asc" | "desc"
	comments, total, err := h.svc.ListByArticleWithParent(uint(articleID), page, limit, 0, sortBy, sortOrder)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": gin.H{"list": comments, "total": total}, "message": "success"})
}

func (h *CommentHandler) Create(c *gin.Context) {
	articleID, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		Nickname     string `json:"nickname"`
		Content      string `json:"content" binding:"required"`
		UserID       *uint  `json:"user_id"`
		UserUsername string `json:"user_username"`
		ParentID     *uint  `json:"parent_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}
	nickname := firstNonEmpty(req.Nickname, firstNonEmpty(req.UserUsername, "匿名星友"))
	comment := &model.Comment{
		ArticleID:   uint(articleID),
		ParentID:    req.ParentID,
		UserID:      req.UserID,
		Nickname:    nickname,
		AvatarColor: "",
		Content:     req.Content,
		Status:      "pending", // 默认待审核，过滤后可能改为 approved/rejected
	}
	if err := h.svc.CreateWithFilter(comment); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}
	// ── 补充填充 avatar_url ──
	fillCommentAvatar(h.db, comment)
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

// fillCommentAvatar 若 comment.UserID 有值，从 users 表查询并赋值 avatar_url
func fillCommentAvatar(db *gorm.DB, c *model.Comment) {
	if c.ParentID != nil {
		// skip avatar fill for reply comments
		return
	}
	if c.UserID != nil && *c.UserID > 0 {
		var url string
		if err := db.Table("users").Select("avatar_url").Where("id = ?", *c.UserID).Scan(&url).Error; err == nil && url != "" {
			c.AvatarURL = url
		}
	}
}

// firstNonEmpty returns s if non-blank, otherwise fallback
func firstNonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

// ─────────────────────────────────────────────────────────
// AdminCommentHandler 后台评论管理（全状态 / 审核 / 删除）
// ─────────────────────────────────────────────────────────

// AdminCommentStore 在 CommentRepo 基础上补充 Admin 方法
type AdminCommentStore interface {
	repository.CommentRepo
	AdminList(db *gorm.DB, page, limit int, statusFilter string) ([]model.Comment, int64, error)
	Approve(db *gorm.DB, id uint) (uint, error) // returns article_id for cache invalidation
	Reject(db *gorm.DB, id uint) (uint, error)   // returns article_id for cache invalidation
	DeleteByID(db *gorm.DB, id uint) (uint, error) // returns article_id for cache invalidation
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

func (s *adminCommentStore) Approve(db *gorm.DB, id uint) (uint, error) {
	var c model.Comment
	if err := db.First(&c, id).Error; err != nil {
		return 0, err
	}
	if err := db.Model(&model.Comment{}).Where("id = ?", id).Update("status", "approved").Error; err != nil {
		return 0, err
	}
	return c.ArticleID, nil
}

func (s *adminCommentStore) Reject(db *gorm.DB, id uint) (uint, error) {
	var c model.Comment
	if err := db.First(&c, id).Error; err != nil {
		return 0, err
	}
	if err := db.Model(&model.Comment{}).Where("id = ?", id).Update("status", "rejected").Error; err != nil {
		return 0, err
	}
	return c.ArticleID, nil
}

func (s *adminCommentStore) DeleteByID(db *gorm.DB, id uint) (uint, error) {
	var c model.Comment
	if err := db.First(&c, id).Error; err != nil {
		return 0, err
	}
	if err := db.Delete(&model.Comment{}, id).Error; err != nil {
		return 0, err
	}
	return c.ArticleID, nil
}

// AdminCommentHandler 后台评论控制器
type AdminCommentHandler struct {
	db     *gorm.DB
	admin  AdminCommentStore
	svc    *service.CommentService
}

func NewAdminCommentHandler(db *gorm.DB) *AdminCommentHandler {
	return NewAdminCommentHandlerWithSvc(db, service.NewCommentService(repository.NewCommentRepo(db)))
}

func NewAdminCommentHandlerWithSvc(db *gorm.DB, svc *service.CommentService) *AdminCommentHandler {
	base := repository.NewCommentRepo(db)
	return &AdminCommentHandler{
		db:     db,
		admin:  &adminCommentStore{CommentRepo: base},
		svc:    svc,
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

// Approve 审核通过评论 → 同时失效该文章缓存
func (h *AdminCommentHandler) Approve(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	articleID, err := h.admin.Approve(h.db, uint(id))
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	h.svc.CacheDelList(articleID)
	c.JSON(200, gin.H{"code": 200, "message": "approved"})
}

// Delete 删除评论 → 同时失效该文章缓存
func (h *AdminCommentHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	articleID, err := h.admin.DeleteByID(h.db, uint(id))
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	h.svc.CacheDelList(articleID)
	c.JSON(200, gin.H{"code": 200, "message": "deleted"})
}

// Reject 审核拒绝评论 → 同时失效该文章缓存
func (h *AdminCommentHandler) Reject(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	articleID, err := h.admin.Reject(h.db, uint(id))
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	h.svc.CacheDelList(articleID)
	c.JSON(200, gin.H{"code": 200, "message": "rejected"})
}
