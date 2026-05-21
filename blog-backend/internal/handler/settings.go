package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/errcode"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"github.com/yourname/hoshizora-blog/internal/service"
	"gorm.io/gorm"
)

// SettingsHandler 站点配置读写
type SettingsHandler struct {
	svc *service.SettingsService
}

func NewSettingsHandler(db *gorm.DB) *SettingsHandler {
	repo := repository.NewSettingsRepo(db)
	return &SettingsHandler{
		svc: service.NewSettingsService(repo),
	}
}

func (h *SettingsHandler) Get(c *gin.Context) {
	s, err := h.svc.Get()
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": s, "message": "success"})
}

func (h *SettingsHandler) Update(c *gin.Context) {
	var req struct {
		SiteName       string `json:"site_name"`
		SiteDesc       string `json:"site_desc"`
		DanmakuEnabled bool   `json:"danmaku_enabled"`
		KanbanEnabled  bool   `json:"kanban_enabled"`
		CommentReview  bool   `json:"comment_review"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": errcode.BadRequest})
		return
	}
	if err := h.svc.Update(&model.Setting{
		SiteName:       req.SiteName,
		SiteDesc:       req.SiteDesc,
		DanmakuEnabled: req.DanmakuEnabled,
		KanbanEnabled:  req.KanbanEnabled,
		CommentReview:  req.CommentReview,
	}); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "updated"})
}
