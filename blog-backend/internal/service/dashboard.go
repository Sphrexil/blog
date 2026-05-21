package service

import (
	"time"

	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/gorm"
)

// DashboardService 数据看板服务
type DashboardService struct {
	db    *gorm.DB
	cache cache.Store
}

func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{db: db}
}

// WithCache 注入进程内缓存
func (s *DashboardService) WithCache(c cache.Store) {
	s.cache = c
}

// statsOverviewKey 看板 Overview 缓存 key
func statsOverviewKey() string {
	return "stats:overview"
}

// statsTrendKey 看板 Trend 缓存 key（按 days 分区）
func statsTrendKey(days int) string {
	return "stats:trend:" + itoa(days)
}

func itoa(i int) string {
	// strconv.Itoa 不会产生 panic，直接内联避免 import
	buf := make([]byte, 0, 22)
	buf = appendInt(buf, i)
	return string(buf)
}

// 辅助：非负整数转字符串
func appendInt(buf []byte, x int) []byte {
	if x == 0 {
		return append(buf, '0')
	}
	digits := []byte{}
	for x > 0 {
		digits = append([]byte{byte(x%10 + '0')}, digits...)
		x /= 10
	}
	return append(buf, digits...)
}

// cacheListEntry 复用同包 article 已定义的泛型结构（另建一份零开销）
type statsCacheEntry struct {
	Data    any
	Expires time.Time
}

func (e *statsCacheEntry) isExpired() bool {
	return time.Now().After(e.Expires)
}

func (s *DashboardService) cacheGet(key string) (any, bool) {
	if s.cache == nil {
		return nil, false
	}
	v, ok := s.cache.Get(key)
	if !ok {
		return nil, false
	}
	entry, ok := v.(*statsCacheEntry)
	if !ok || entry == nil || entry.isExpired() {
		return nil, false
	}
	return entry.Data, true
}

func (s *DashboardService) cacheSet(key string, data any, ttl time.Duration) {
	if s.cache != nil {
		entry := &statsCacheEntry{Data: data, Expires: time.Now().Add(ttl)}
		s.cache.Set(key, entry, ttl)
	}
}

func (s *DashboardService) cacheDelStats() {
	if s.cache == nil {
		return
	}
	s.cache.DelByPrefix("stats:")
}

// OverviewResp 看板统计数据（扩展版，含 top_articles 和 recent_comments）
type OverviewResp struct {
	TotalArticles   int64              `json:"total_articles"`
	TotalViews      int64              `json:"total_views"`
	TotalComments   int64              `json:"total_comments"`
	PendingReviews  int64              `json:"pending_comments"`
	TopArticles     []TopArticleItem   `json:"top_articles"`
	RecentComments  []model.Comment    `json:"recent_comments"`
}

// TopArticleItem 看板热门文章条目
type TopArticleItem struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	ViewCount int    `json:"view_count"`
	LikeCount int    `json:"like_count"`
}

func (s *DashboardService) Overview() (*OverviewResp, error) {
	if data, ok := s.cacheGet(statsOverviewKey()); ok {
		resp, ok2 := data.(*OverviewResp)
		if ok2 {
			return resp, nil
		}
	}

	var resp OverviewResp

	// 文章总数
	if err := s.db.Table("articles").Count(&resp.TotalArticles).Error; err != nil {
		return nil, err
	}
	// 总阅读量（预分配指针避免 int→int64 Scan 问题）
	views := int64(0)
	if err := s.db.Table("articles").Select("COALESCE(SUM(view_count),0)").Scan(&views).Error; err != nil {
		return nil, err
	}
	resp.TotalViews = views
	// 评论总数
	if err := s.db.Table("comments").Count(&resp.TotalComments).Error; err != nil {
		return nil, err
	}
	// 待审核评论
	if err := s.db.Table("comments").Where("status = ?", "pending").Count(&resp.PendingReviews).Error; err != nil {
		return nil, err
	}

	// 热门文章 TOP 5（按阅读量降序）
	if err := s.db.Model(&model.Article{}).
		Select("id", "title", "view_count", "like_count").
		Order("view_count DESC").
		Limit(5).
		Find(&resp.TopArticles).Error; err != nil {
		return nil, err
	}

	// 最新评论 5 条（关联文章标题）
	if err := s.db.Model(&model.Comment{}).
		Select("id", "article_id", "user_id", "nickname", "avatar_color", "content", "likes", "status", "created_at").
		Order("created_at DESC").
		Limit(5).
		Find(&resp.RecentComments).Error; err != nil {
		return nil, err
	}

	respCopy := resp
	s.cacheSet(statsOverviewKey(), &respCopy, 5*time.Minute)
	return &resp, nil
}

// Trend 最近 N 天的访问量趋势（按 created_at 日期聚合 article view_count）
type TrendPoint struct {
	Date  string `json:"date"` // "2025-05-01"
	Views int64  `json:"views"`
}

// Trend 最近 N 天的访问量趋势（按 created_at 日期聚合 article view_count）
func (s *DashboardService) Trend(days int) ([]TrendPoint, error) {
	if days < 1 {
		days = 7
	}

	if data, ok := s.cacheGet(statsTrendKey(days)); ok {
		points, ok2 := data.(*[]TrendPoint)
		if ok2 {
			return *points, nil
		}
	}

	var points []TrendPoint
	err := s.db.Table("articles").
		Select("DATE(created_at) as date, SUM(view_count) as views").
		Group("DATE(created_at)").
		Order("date DESC").
		Limit(days).
		Scan(&points).Error
	if err != nil {
		return nil, err
	}
	pointsCopy := points
	s.cacheSet(statsTrendKey(days), &pointsCopy, 3*time.Minute)
	return points, nil
}
