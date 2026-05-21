package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/errcode"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"github.com/yourname/hoshizora-blog/internal/service"
	"gorm.io/gorm"
)

type LikeHandler struct {
	svc *service.LikeService
}

func NewLikeHandler(db *gorm.DB) *LikeHandler {
	repo := repository.NewLikeRepo(db)
	return &LikeHandler{svc: service.NewLikeService(repo)}
}

// NewLikeHandlerWithSvc 外部注入 svc
func NewLikeHandlerWithSvc(svc *service.LikeService) *LikeHandler {
	return &LikeHandler{svc: svc}
}

func (h *LikeHandler) ToggleLike(c *gin.Context) {
	articleID, _ := strconv.Atoi(c.Param("id"))
	userID := c.MustGet("user_id").(uint)

	err := h.svc.Toggle(uint(articleID), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "ok"})
}

func (h *LikeHandler) ToggleBookmark(c *gin.Context) {
	articleID, _ := strconv.Atoi(c.Param("id"))
	userID := c.MustGet("user_id").(uint)

	err := h.svc.ToggleBookmark(uint(articleID), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "message": "ok"})
}