package service

import (
	"errors"
	"time"

	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
)

type CommentService struct {
	repo  repository.CommentRepo
	cache cache.Store
}

func NewCommentService(repo repository.CommentRepo) *CommentService {
	return &CommentService{repo: repo}
}

// WithCache 注入缓存（config.Load / main.go 调用）
func (s *CommentService) WithCache(c cache.Store) {
	s.cache = c
}

// cacheGetList 从缓存读取评论列表
func (s *CommentService) cacheGetList(key string) ([]model.Comment, int64, bool) {
	if s.cache == nil {
		return nil, 0, false
	}
	v, ok := s.cache.Get(key)
	if !ok {
		return nil, 0, false
	}
	entry, ok := v.(*cacheListEntry[model.Comment])
	if !ok || entry == nil || entry.isExpired() {
		return nil, 0, false
	}
	return entry.Items, entry.Total, true
}

// cacheSetList 写入评论列表缓存
func (s *CommentService) cacheSetList(key string, items []model.Comment, total int64, ttl time.Duration) {
	if s.cache != nil {
		entry := &cacheListEntry[model.Comment]{Items: items, Total: total, Expires: time.Now().Add(ttl)}
		s.cache.Set(key, entry, ttl)
	}
}

// cacheDelList 失效某篇文章的评论列表缓存（前缀匹配）
func (s *CommentService) cacheDelList(articleID uint) {
	if s.cache == nil {
		return
	}
	s.cache.DelByPrefix(cache.CommentListKey(articleID, 0)) // prefix = "article:comments:{id}"
}

// ListByArticle 按文章 ID 查询评论列表（含缓存）
func (s *CommentService) ListByArticle(articleID uint, page, limit int) ([]model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	key := cache.CommentListKey(articleID, page)
	if items, total, ok := s.cacheGetList(key); ok {
		return items, total, nil
	}
	comments, total, err := s.repo.ListByArticle(articleID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	s.cacheSetList(key, comments, total, 3*time.Minute)
	return comments, total, nil
}

// Create 写操作后同时失效该文章评论列表缓存
func (s *CommentService) Create(c *model.Comment) error {
	if c.Content == "" {
		return errors.New("content is required")
	}
	if c.Nickname == "" {
		return errors.New("nickname is required")
	}
	if err := s.repo.Create(c); err != nil {
		return err
	}
	s.cacheDelList(c.ArticleID)
	return nil
}

func (s *CommentService) IncrLikes(id uint) error {
	return s.repo.IncrLikes(id)
}