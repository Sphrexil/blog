package service

import (
	"errors"

	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
)

// CategoryService 分类业务逻辑
type CategoryService struct {
	repo repository.CategoryRepo
}

func NewCategoryService(repo repository.CategoryRepo) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) List() ([]model.Category, error) {
	return s.repo.List()
}

func (s *CategoryService) GetBySlug(slug string) (*model.Category, error) {
	return s.repo.GetBySlug(slug)
}

func (s *CategoryService) Create(c *model.Category) error {
	if c.Name == "" || c.Slug == "" {
		return errors.New("name and slug are required")
	}
	return s.repo.Create(c)
}

func (s *CategoryService) Update(c *model.Category) error {
	if c.Name == "" || c.Slug == "" {
		return errors.New("name and slug are required")
	}
	return s.repo.Update(c)
}

func (s *CategoryService) Delete(id uint) error {
	return s.repo.Delete(id)
}
