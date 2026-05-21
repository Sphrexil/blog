package repository

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

// MediaRepo 媒体文件持久化接口
type MediaRepo interface {
	List(userID *uint, page, limit int) ([]model.Media, int64, error)
	GetByID(id uint) (*model.Media, error)
	Create(m *model.Media) error
	Delete(id uint) error
}

type mediaRepo struct{ db *gorm.DB }

func NewMediaRepo(db *gorm.DB) MediaRepo {
	return &mediaRepo{db: db}
}

func (r *mediaRepo) List(userID *uint, page, limit int) ([]model.Media, int64, error) {
	var items []model.Media
	tx := r.db.Model(&model.Media{})
	if userID != nil {
		tx = tx.Where("uploaded_by = ?", *userID)
	}
	var total int64
	tx.Count(&total)
	err := tx.Order("created_at DESC").Offset((page-1)*limit).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *mediaRepo) GetByID(id uint) (*model.Media, error) {
	var m model.Media
	err := r.db.First(&m, id).Error
	return &m, err
}

func (r *mediaRepo) Create(m *model.Media) error {
	return r.db.Create(m).Error
}

func (r *mediaRepo) Delete(id uint) error {
	return r.db.Delete(&model.Media{}, id).Error
}
