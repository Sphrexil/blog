package model

import "time"

// Setting 站点配置（固定单行，id=1）
type Setting struct {
	ID              uint   `gorm:"primaryKey" json:"-"`
	SiteName        string `json:"site_name"`
	SiteDesc        string `json:"site_desc"`
	DanmakuEnabled  bool   `json:"danmaku_enabled"`
	KanbanEnabled   bool   `json:"kanban_enabled"`
	CommentReview   bool   `json:"comment_review"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Setting) TableName() string { return "settings" }
