package repository

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

type CommentRepo interface {
	ListByArticle(articleID uint, page, limit int) ([]model.Comment, int64, error)
	ListByArticleWithStatus(articleID uint, page, limit int, statusFilter string, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error)
	ListByArticleWithParent(articleID uint, page, limit int, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error)
	ListByArticleWithStatusAndParent(articleID uint, page, limit int, statusFilter string, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error)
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

func (r *commentRepo) ListByArticleWithStatus(articleID uint, page, limit int, statusFilter string, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64
	tx := r.db.Model(&model.Comment{}).Where("article_id = ?", articleID)
	if statusFilter != "" {
		tx = tx.Where("status = ?", statusFilter)
	}
	if parentID > 0 {
		tx = tx.Where("parent_id = ?", parentID)
	} else {
		tx = tx.Where("parent_id = ?", 0)
	}
	tx.Count(&total)
	err := tx.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&comments).Error
	return comments, total, err
}

func (r *commentRepo) ListByArticleWithParent(articleID uint, page, limit int, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error) {
	return r.ListByArticleWithStatus(articleID, page, limit, "", parentID, sortBy, sortOrder)
}

func (r *commentRepo) ListByArticleWithStatusAndParent(articleID uint, page, limit int, statusFilter string, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error) {
	return r.ListByArticleWithStatus(articleID, page, limit, statusFilter, parentID, sortBy, sortOrder)
}