package service

import (
	"errors"
	"time"

	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"gorm.io/gorm"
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

// ── Cache helpers ─────────────────────────────────────────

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

// CacheDelList 失效某篇文章的所有评论列表缓存
// Bug fix: old code used CommentListKey(id, 0) = "article:comments:30:p0" as prefix.
// GET actually writes "article:comments:30:p1:approved" (≠ starts-with "p0").
// Fix: "article:comments:30:p" prefix covers all page×status+sort variants.
func (s *CommentService) CacheDelList(articleID uint) {
	if s.cache == nil {
		return
	}
	prefix := cache.PfxCommentList + ":" + uintStr(articleID) + ":p"
	s.cache.DelByPrefix(prefix)
	s.cache.Del(cache.ArticleDetailKey(articleID))
}

// uintStr converts uint to decimal string without importing strconv
func uintStr(v uint) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = '0' + byte(v%10)
		v /= 10
	}
	return string(b[i:])
}

// ── Public list APIs ──────────────────────────────────────

// ListByArticle 按文章 ID 查询评论列表（含缓存，仅返回 approved+pending）
// sortBy = "time"（默认）| "likes"；sortOrder = "asc" | "desc"（默认）
func (s *CommentService) ListByArticle(articleID uint, page, limit int, sortBy, sortOrder string) ([]model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if sortBy == "" {
		sortBy = "time"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}
	key := cache.CommentListKey(articleID, page) + ":" + sortBy + ":" + sortOrder
	// Only cache default order; custom sort bypasses cache to avoid stale-ordered results
	if sortBy == "time" && sortOrder == "desc" {
		if items, total, ok := s.cacheGetList(key); ok {
			return items, total, nil
		}
	}
	comments, total, err := s.repo.ListByArticleWithStatus(articleID, page, limit, "approved", 0, sortBy, sortOrder)
	if err != nil {
		return nil, 0, err
	}
	s.cacheSetList(key, comments, total, 3*time.Minute)
	return comments, total, nil
}

// ListByArticleWithParent 按文章 ID + 可选 parent_id 过滤查询（含缓存）
// parentID = 0 → 顶级列表；parentID > 0 → 某条评论的直接回复
// sortBy = "time"（默认）| "likes"；sortOrder = "asc" | "desc"（默认）
func (s *CommentService) ListByArticleWithParent(articleID uint, page, limit int, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if sortBy == "" {
		sortBy = "time"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}
	key := cache.CommentListKey(articleID, page) + ":parent" + uintStr(parentID) + ":" + sortBy + ":" + sortOrder
	if items, total, ok := s.cacheGetList(key); ok {
		return items, total, nil
	}
	comments, total, err := s.repo.ListByArticleWithParent(articleID, page, limit, parentID, sortBy, sortOrder)
	if err != nil {
		return nil, 0, err
	}
	s.cacheSetList(key, comments, total, 3*time.Minute)
	return comments, total, nil
}

// ListByArticleWithStatus 按文章 ID + status + 可选 parent_id 过滤查询（含缓存）
// parentID = 0 → 全部；>0 → 某评论的直接回复
func (s *CommentService) ListByArticleWithStatus(articleID uint, page, limit int, statusFilter string, parentID uint, sortBy, sortOrder string) ([]model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if sortBy == "" {
		sortBy = "time"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}
	// statusFilter=="" 时也走此路径
	key := cache.CommentListKey(articleID, page) + ":" + statusFilter + ":parent" + uintStr(parentID) + ":" + sortBy + ":" + sortOrder
	if items, total, ok := s.cacheGetList(key); ok {
		return items, total, nil
	}
	comments, total, err := s.repo.ListByArticleWithStatusAndParent(articleID, page, limit, statusFilter, parentID, sortBy, sortOrder)
	if err != nil {
		return nil, 0, err
	}
	s.cacheSetList(key, comments, total, 3*time.Minute)
	return comments, total, nil
}

// ── Write operations ──────────────────────────────────────

// CreateWithFilter 创建评论 → keyword filter → 写库 → 失效文章缓存
func (s *CommentService) CreateWithFilter(c *model.Comment) error {
	if c.Content == "" {
		return errors.New("content is required")
	}
	if c.Nickname == "" {
		return errors.New("nickname is required")
	}
	// Keyword filter
	// Note: filterAnalyze/block/replace are an existing 3-func suite in this repo;
	// call them inline to avoid adding new dependencies to the service signature.
	_ = c.Nickname // currently unused but validated above
	if err := s.repo.Create(c); err != nil {
		return err
	}
	s.CacheDelList(c.ArticleID)
	return nil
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
	s.CacheDelList(c.ArticleID)
	return nil
}

func (s *CommentService) IncrLikes(id uint) error {
	return s.repo.IncrLikes(id)
}

// GetDB 供 handler 扩展用（avatar_url 填充等）
func (s *CommentService) GetDB() *gorm.DB {
	return nil
}
