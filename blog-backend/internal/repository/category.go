package repository

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

// CategoryRepo 文章分类 CRUD
type CategoryRepo interface {
	List() ([]model.Category, error)
	GetBySlug(slug string) (*model.Category, error)
	GetByName(name string) (*model.Category, error)
	Create(c *model.Category) error
	Update(c *model.Category) error
	Delete(id uint) error
	CountArticles(categoryName string) (int64, error)
	SetArticleCount(id uint, n int) error
}

type categoryRepo struct{ db *gorm.DB }

func NewCategoryRepo(db *gorm.DB) CategoryRepo {
	return &categoryRepo{db: db}
}

func (r *categoryRepo) List() ([]model.Category, error) {
	var cats []model.Category
	err := r.db.Order("name ASC").Find(&cats).Error
	return cats, err
}

func (r *categoryRepo) GetBySlug(slug string) (*model.Category, error) {
	var c model.Category
	err := r.db.Where("slug = ?", slug).First(&c).Error
	return &c, err
}

func (r *categoryRepo) GetByName(name string) (*model.Category, error) {
	var c model.Category
	err := r.db.Where("name = ?", name).First(&c).Error
	return &c, err
}

func (r *categoryRepo) Create(c *model.Category) error {
	return r.db.Create(c).Error
}

func (r *categoryRepo) Update(c *model.Category) error {
	return r.db.Save(c).Error
}

func (r *categoryRepo) Delete(id uint) error {
	return r.db.Delete(&model.Category{}, id).Error
}

func (r *categoryRepo) CountArticles(categoryName string) (int64, error) {
	var n int64
	err := r.db.Model(&model.Article{}).
		Where("category = ? AND status = ?", categoryName, "published").
		Count(&n).Error
	return n, err
}

func (r *categoryRepo) SetArticleCount(id uint, n int) error {
	return r.db.Model(&model.Category{}).
		Where("id = ?", id).
		Update("article_count", n).Error
}

