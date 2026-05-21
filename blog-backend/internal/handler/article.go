package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/errcode"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"github.com/yourname/hoshizora-blog/internal/service"
	"gorm.io/gorm"
)

// ArticleHandler 文章处理器
type ArticleHandler struct {
	svc         *service.ArticleService
	viewCounter *cache.ViewCounter // optional, nil-safe
}

// NewArticleHandler 使用 DB 直接构造（兼容旧调用）
func NewArticleHandler(db *gorm.DB) *ArticleHandler {
	repo := repository.NewArticleRepo(db)
	svc := service.NewArticleService(repo)
	return &ArticleHandler{svc: svc}
}

// NewArticleHandlerWithSvc 使用已构造的 Service（允许注入 cache 等）
func NewArticleHandlerWithSvc(svc *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

// WithViewCounter 注入 ViewCounter（可选，缺省走直接 DB 写）
func (h *ArticleHandler) WithViewCounter(vc *cache.ViewCounter) {
	h.viewCounter = vc
}

func (h *ArticleHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	category := c.Query("category")
	query := c.Query("q")

	articles, total, err := h.svc.List(page, limit, category, query)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": gin.H{"list": articles, "total": total}, "message": "success"})
}

func (h *ArticleHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	article, err := h.svc.GetByID(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"code": 404, "message": errcode.ArticleNotFound})
		return
	}
	// ── ④⑥ 异步累加浏览量 ──
	go func() {
		if h.viewCounter != nil {
			h.viewCounter.Incr(uint(id))
		} else {
			_ = h.svc.IncrView(uint(id))
		}
	}()
	c.JSON(200, gin.H{"code": 200, "data": article, "message": "success"})
}

func (h *ArticleHandler) Create(c *gin.Context) {
	var req struct {
		Title    string `json:"title" binding:"required"`
		Content  string `json:"content" binding:"required"`
		Category string `json:"category"`
		Cover    string `json:"cover"`
		Excerpt  string `json:"excerpt"`
		Slug     string `json:"slug"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	article := &model.Article{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Cover:    req.Cover,
		Excerpt:  req.Excerpt,
		Slug:     req.Slug,
		Status:   "published",
	}
	if err := h.svc.Create(article); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.ArticleCreate})
		return
	}
	c.JSON(201, gin.H{"code": 201, "data": article, "message": "created"})
}

func (h *ArticleHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		Category string `json:"category"`
		Cover    string `json:"cover"`
		Excerpt  string `json:"excerpt"`
		Slug     string `json:"slug"`
		Status   string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	article := &model.Article{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Cover:    req.Cover,
		Excerpt:  req.Excerpt,
		Slug:     req.Slug,
		Status:   req.Status,
	}
	if err := h.svc.Update(uint(id), article); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.ArticleUpdate})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "updated"})
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(uint(id)); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.ArticleDelete})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "deleted"})
}
