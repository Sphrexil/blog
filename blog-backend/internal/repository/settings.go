package repository

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

// SettingsRepo 站点配置（单行 KV，固定 id=1）
type SettingsRepo interface {
	Get() (*model.Setting, error)
	Create(s *model.Setting) error
	Update(s *model.Setting) error
}

type settingsRepo struct{ db *gorm.DB }

func NewSettingsRepo(db *gorm.DB) SettingsRepo {
	return &settingsRepo{db: db}
}

func (r *settingsRepo) Get() (*model.Setting, error) {
	var s model.Setting
	err := r.db.Where("id = ?", 1).First(&s).Error
	return &s, err
}

func (r *settingsRepo) Create(s *model.Setting) error {
	return r.db.Create(s).Error
}

func (r *settingsRepo) Update(s *model.Setting) error {
	return r.db.Where("id = ?", 1).Updates(s).Error
}
