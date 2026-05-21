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

// AdminHandler 管理员通用路由
type AdminHandler struct {
	db      *gorm.DB
	artSvc  *service.ArticleService
	catSvc  *service.CategoryService
}

func NewAdminHandler(db *gorm.DB) *AdminHandler {
	return &AdminHandler{
		db:     db,
		artSvc: service.NewArticleService(repository.NewArticleRepo(db)),
		catSvc: service.NewCategoryService(repository.NewCategoryRepo(db)),
	}
}

// NewAdminHandlerWithSvc 传入已构造的 artSvc / catSvc（注入 cache 等）
func NewAdminHandlerWithSvc(db *gorm.DB, artSvc *service.ArticleService, catSvc *service.CategoryService) *AdminHandler {
	return &AdminHandler{db: db, artSvc: artSvc, catSvc: catSvc}
}

// ── 文章批量删除 ──────────────────────────────────────

type batchDeleteReq struct {
	IDs []uint `json:"ids" binding:"required"`
}

func (h *AdminHandler) BatchDeleteArticles(c *gin.Context) {
	var req batchDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": errcode.BadRequest})
		return
	}
	if len(req.IDs) == 0 {
		c.JSON(400, gin.H{"code": 400, "message": "ids required"})
		return
	}
	for _, id := range req.IDs {
		if err := h.artSvc.Delete(id); err != nil {
			c.JSON(500, gin.H{"code": 500, "message": errcode.ArticleDelete})
			return
		}
	}
	c.JSON(200, gin.H{"code": 200, "message": "deleted"})
}

// ── 分类 CRUD ────────────────────────────────────────

func (h *AdminHandler) ListCategories(c *gin.Context) {
	cats, err := h.catSvc.List()
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": cats, "message": "success"})
}

func (h *AdminHandler) CreateCategory(c *gin.Context) {
	var req model.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": errcode.BadRequest})
		return
	}
	if err := h.catSvc.Create(&req); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(201, gin.H{"code": 201, "data": req, "message": "created"})
}

func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req model.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": errcode.BadRequest})
		return
	}
	req.ID = uint(id)
	if err := h.catSvc.Update(&req); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": req, "message": "updated"})
}

func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.catSvc.Delete(uint(id)); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "deleted"})
}

// ── 用户角色切换 ─────────────────────────────────────

func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	userID, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		IsAdmin bool `json:"is_admin"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": errcode.BadRequest})
		return
	}
	if err := h.db.Model(&model.User{}).Where("id = ?", userID).Update("is_admin", req.IsAdmin).Error; err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "updated"})
}

// ListUsers 用户列表
func (h *AdminHandler) ListUsers(c *gin.Context) {
	var users []model.User
	if err := h.db.Order("created_at DESC").Find(&users).Error; err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": users, "message": "success"})
}

// DeleteUser 删除用户
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.db.Delete(&model.User{}, id).Error; err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "deleted"})
}

// CategoryHandler 公开分类列表（供读者/编辑用）
type CategoryHandler struct {
	db    *gorm.DB
	svc   *service.CategoryService
	repo  repository.CategoryRepo
}

func NewCategoryHandler(db *gorm.DB) *CategoryHandler {
	repo := repository.NewCategoryRepo(db)
	return &CategoryHandler{
		db:   db,
		svc:  service.NewCategoryService(repo),
		repo: repo,
	}
}

func (h *CategoryHandler) List(c *gin.Context) {
	cats, err := h.ListAll()
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": cats, "message": "success"})
}

func (h *CategoryHandler) ListAll() ([]model.Category, error) {
	return h.svc.List()
}
