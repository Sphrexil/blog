package model

import "time"

// Category 文章分类
type Category struct {
	ID           uint   `gorm:"primarykey" json:"id"`
	Name         string `json:"name"`            // 显示名称（如 "技术"）
	Slug         string `gorm:"uniqueIndex" json:"slug"` // URL 别名（如 "tech"）
	Description  string `json:"description"`
	Color        string `json:"color"`           // 标签颜色 hex
	ArticleCount int    `json:"article_count"`   // 只读冗余，缓存时用
	CreatedAt    time.Time `json:"created_at"`
}

func (Category) TableName() string { return "categories" }
