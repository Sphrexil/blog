package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/errcode"
	"github.com/yourname/hoshizora-blog/internal/service"
	"gorm.io/gorm"
)

// DashboardHandler 数据看板
type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	return &DashboardHandler{svc: service.NewDashboardService(db)}
}

func (h *DashboardHandler) WithCache(c cache.Store) {
	h.svc.WithCache(c)
}

func (h *DashboardHandler) Overview(c *gin.Context) {
	data, err := h.svc.Overview()
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": data, "message": "success"})
}

func (h *DashboardHandler) Trend(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	points, err := h.svc.Trend(days)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": errcode.InternalError})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": points, "message": "success"})
}
