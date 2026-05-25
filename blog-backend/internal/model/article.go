package model

import (
	"time"
)

type Article struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Title     string    `gorm:"not null" json:"title"`
	Slug      string    `gorm:"uniqueIndex;not null" json:"slug"`
	Excerpt   string    `json:"excerpt"`
	Content   string    `gorm:"not null" json:"content"`
	Category  string    `gorm:"default:'life'" json:"category"`
	Cover     string    `json:"cover"`
	Status    string    `gorm:"default:'published'" json:"status"`
	ViewCount int       `gorm:"default:0" json:"view_count"`
	LikeCount int       `gorm:"default:0" json:"like_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Comments []Comment `gorm:"foreignKey:ArticleID" json:"comments,omitempty"`
	Likes    []Like    `gorm:"foreignKey:ArticleID" json:"likes,omitempty"`
}

func (Article) TableName() string { return "articles" }

type Comment struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	ArticleID   uint      `gorm:"not null;index" json:"article_id"`
	ParentID    *uint     `gorm:"index" json:"parent_id,omitempty"`
	UserID      *uint     `json:"user_id"`
	Nickname    string    `gorm:"not null" json:"nickname"`
	AvatarColor string    `gorm:"default:'#ff6b9d'" json:"avatar_color"`
	AvatarURL   string    `json:"avatar_url"`
	Content     string    `gorm:"not null" json:"content"`
	Likes       int       `gorm:"default:0" json:"likes"`
	Status      string    `gorm:"default:'approved'" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Comment) TableName() string { return "comments" }

type User struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Username  string    `gorm:"uniqueIndex;not null" json:"username"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	AvatarURL string    `json:"avatar_url"`
	IsAdmin   bool      `gorm:"default:false" json:"is_admin"`
	CreatedAt time.Time `json:"created_at"`
}

func (User) TableName() string { return "users" }

type Like struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	ArticleID uint      `gorm:"not null;index" json:"article_id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (Like) TableName() string { return "likes" }

type Bookmark struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	ArticleID uint      `gorm:"not null;index" json:"article_id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (Bookmark) TableName() string { return "bookmarks" }