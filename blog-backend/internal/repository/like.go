package repository

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

type LikeRepo interface {
	FindByArticleAndUser(articleID, userID uint) (*model.Like, error)
	Create(l *model.Like) error
	Delete(id uint) error
	FindBookmarkByArticleAndUser(articleID, userID uint) (*model.Bookmark, error)
	CreateBookmark(b *model.Bookmark) error
	DeleteBookmark(id uint) error
}

type likeRepo struct{ db *gorm.DB }

func NewLikeRepo(db *gorm.DB) LikeRepo {
	return &likeRepo{db: db}
}

func (r *likeRepo) FindByArticleAndUser(articleID, userID uint) (*model.Like, error) {
	var l model.Like
	err := r.db.Where("article_id = ? AND user_id = ?", articleID, userID).First(&l).Error
	return &l, err
}

func (r *likeRepo) Create(l *model.Like) error {
	return r.db.Create(l).Error
}

func (r *likeRepo) Delete(id uint) error {
	return r.db.Where("id = ?", id).Delete(&model.Like{}).Error
}

func (r *likeRepo) FindBookmarkByArticleAndUser(articleID, userID uint) (*model.Bookmark, error) {
	var b model.Bookmark
	err := r.db.Where("article_id = ? AND user_id = ?", articleID, userID).First(&b).Error
	return &b, err
}

func (r *likeRepo) CreateBookmark(b *model.Bookmark) error {
	return r.db.Create(b).Error
}

func (r *likeRepo) DeleteBookmark(id uint) error {
	return r.db.Where("id = ?", id).Delete(&model.Bookmark{}).Error
}