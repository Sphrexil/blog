package repository

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

type CommentRepo interface {
	ListByArticle(articleID uint, page, limit int) ([]model.Comment, int64, error)
	Create(c *model.Comment) error
	IncrLikes(id uint) error
}

type commentRepo struct{ db *gorm.DB }

func NewCommentRepo(db *gorm.DB) CommentRepo {
	return &commentRepo{db: db}
}

func (r *commentRepo) ListByArticle(articleID uint, page, limit int) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64
	tx := r.db.Model(&model.Comment{}).Where("article_id = ? AND status = ?", articleID, "approved")
	tx.Count(&total)
	err := tx.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&comments).Error
	return comments, total, err
}

func (r *commentRepo) Create(c *model.Comment) error {
	return r.db.Create(c).Error
}

func (r *commentRepo) IncrLikes(id uint) error {
	return r.db.Model(&model.Comment{}).Where("id = ?", id).UpdateColumn("likes", gorm.Expr("likes + 1")).Error
}