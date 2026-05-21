package service

import (
	"errors"

	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
)

// MediaService 媒体文件业务逻辑
type MediaService struct {
	repo repository.MediaRepo
}

func NewMediaService(repo repository.MediaRepo) *MediaService {
	return &MediaService{repo: repo}
}

func (s *MediaService) List(userID *uint, page, limit int) ([]model.Media, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.List(userID, page, limit)
}

func (s *MediaService) GetByID(id uint) (*model.Media, error) {
	return s.repo.GetByID(id)
}

func (s *MediaService) Create(m *model.Media) error {
	if m.Filename == "" || m.URL == "" {
		return errors.New("filename and url are required")
	}
	return s.repo.Create(m)
}

func (s *MediaService) Delete(id uint) error {
	return s.repo.Delete(id)
}
