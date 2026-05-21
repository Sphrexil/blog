package repository

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

type ArticleRepo interface {
	List(page, limit int, category, query string) ([]model.Article, int64, error)
	GetByID(id uint) (*model.Article, error)
	Create(a *model.Article) error
	Update(a *model.Article) error
	Delete(id uint) error
	IncrView(id uint) error
}

type articleRepo struct{ db *gorm.DB }

func NewArticleRepo(db *gorm.DB) ArticleRepo {
	return &articleRepo{db: db}
}

func (r *articleRepo) List(page, limit int, category, query string) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64
	tx := r.db.Model(&model.Article{}).Where("status = ?", "published")
	if category != "" {
		tx = tx.Where("category = ?", category)
	}
	if query != "" {
		tx = tx.Where("title LIKE ? OR excerpt LIKE ?", "%"+query+"%", "%"+query+"%")
	}
	tx.Count(&total)
	err := tx.Order("created_at DESC").Offset((page-1)*limit).Limit(limit).Find(&articles).Error
	return articles, total, err
}

func (r *articleRepo) GetByID(id uint) (*model.Article, error) {
	var a model.Article
	err := r.db.First(&a, id).Error
	return &a, err
}

func (r *articleRepo) IncrView(id uint) error {
	return r.db.Model(&model.Article{}).
		Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

func (r *articleRepo) Create(a *model.Article) error {
	return r.db.Create(a).Error
}

func (r *articleRepo) Update(a *model.Article) error {
	return r.db.Save(a).Error
}

func (r *articleRepo) Delete(id uint) error {
	return r.db.Where("id = ?", id).Delete(&model.Article{}).Error
}
