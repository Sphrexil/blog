package service

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
)

type LikeService struct {
	repo repository.LikeRepo
}

func NewLikeService(repo repository.LikeRepo) *LikeService {
	return &LikeService{repo: repo}
}

func (s *LikeService) Toggle(articleID, userID uint) error {
	existing, err := s.repo.FindByArticleAndUser(articleID, userID)
	if err != nil {
		// record not found → treat as "not yet liked" and proceed to create
		return s.repo.Create(&model.Like{ArticleID: articleID, UserID: userID})
	}
	return s.repo.Delete(existing.ID)
}

func (s *LikeService) ToggleBookmark(articleID, userID uint) error {
	existing, err := s.repo.FindBookmarkByArticleAndUser(articleID, userID)
	if err != nil {
		return s.repo.CreateBookmark(&model.Bookmark{ArticleID: articleID, UserID: userID})
	}
	return s.repo.DeleteBookmark(existing.ID)
}