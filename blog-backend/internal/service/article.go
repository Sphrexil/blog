package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yourname/hoshizora-blog/internal/adapter"
	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
)

// ArticleService 文章业务逻辑
type ArticleService struct {
	repo  repository.ArticleRepo
	cache cache.Store
	// catRepo 用于文章写操作后同步分类计数（可选）
	catRepo repository.CategoryRepo
	// slugGen slug 生成适配器（可选，空时 Create 跳过自动生成）
	slugGen adapter.SlugGen
}

func NewArticleService(repo repository.ArticleRepo) *ArticleService {
	return &ArticleService{repo: repo}
}

// NewArticleServiceWithCatRepo 附加 catRepo 用于写后同步分类计数
func NewArticleServiceWithCatRepo(repo repository.ArticleRepo, catRepo repository.CategoryRepo) *ArticleService {
	return &ArticleService{repo: repo, catRepo: catRepo}
}

// WithCatRepo 注入分类 repository
func (s *ArticleService) WithCatRepo(r repository.CategoryRepo) {
	s.catRepo = r
}

// WithCache 注入缓存（config.Load 调用）
func (s *ArticleService) WithCache(c cache.Store) {
	s.cache = c
}

// WithSlugGen 注入 slug 生成适配器
func (s *ArticleService) WithSlugGen(g adapter.SlugGen) {
	s.slugGen = g
}

// ── 缓存辅助 ──

func (s *ArticleService) cacheGetDetail(id uint) (*model.Article, bool) {
	if s.cache == nil {
		return nil, false
	}
	v, ok := s.cache.Get(cache.ArticleDetailKey(id))
	if !ok {
		return nil, false
	}
	a, ok := v.(*model.Article)
	return a, ok
}

func (s *ArticleService) cacheSetDetail(a *model.Article) {
	if s.cache != nil {
		s.cache.Set(cache.ArticleDetailKey(a.ID), a, 10*time.Minute)
	}
}

func (s *ArticleService) cacheDelDetail(id uint) {
	if s.cache != nil {
		s.cache.Del(cache.ArticleDetailKey(id))
	}
}

// cacheListEntry 用于缓存列表页数据（泛型值类型）
type cacheListEntry[T any] struct {
	Items   []T
	Total   int64
	Expires time.Time
}

func (e *cacheListEntry[T]) isExpired() bool {
	return time.Now().After(e.Expires)
}

func (s *ArticleService) cacheGetList(key string) ([]model.Article, int64, bool) {
	if s.cache == nil {
		return nil, 0, false
	}
	v, ok := s.cache.Get(key)
	if !ok {
		return nil, 0, false
	}
	entry, ok := v.(*cacheListEntry[model.Article])
	if !ok || entry == nil || entry.isExpired() {
		return nil, 0, false
	}
	return entry.Items, entry.Total, true
}

func (s *ArticleService) cacheSetList(key string, items []model.Article, total int64, ttl time.Duration) {
	if s.cache != nil {
		entry := &cacheListEntry[model.Article]{Items: items, Total: total, Expires: time.Now().Add(ttl)}
		s.cache.Set(key, entry, ttl)
	}
}

func (s *ArticleService) cacheDelList() {
	if s.cache != nil {
		s.cache.DelByPrefix(cache.PfxArticleList)
	}
}

func (s *ArticleService) cacheDelByCat(category string) {
	if s.cache == nil || category == "" {
		return
	}
	// 遍历 keyList，命中 articles:list:*:c{category}:* 即删除（缺省 fallback 保安全）
	s.cache.DelByPrefix(cache.PfxArticleList + ":c" + category)
}

func (s *ArticleService) syncCatCount(name string) {
	if s.catRepo == nil || name == "" {
		return
	}
	cat, err := s.catRepo.GetByName(name)
	if err != nil {
		return
	}
	n, err := s.catRepo.CountArticles(name)
	if err != nil {
		return
	}
	_ = s.catRepo.SetArticleCount(cat.ID, int(n))
}

// ── 业务方法 ──

func (s *ArticleService) List(page, limit int, category, query string) ([]model.Article, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	key := cache.ArticleListKey(page, limit, category, query)
	if items, total, ok := s.cacheGetList(key); ok {
		return items, total, nil
	}
	articles, total, err := s.repo.List(page, limit, category, query)
	if err != nil {
		return nil, 0, err
	}
	s.cacheSetList(key, articles, total, 5*time.Minute)
	return articles, total, nil
}

func (s *ArticleService) GetByID(id uint) (*model.Article, error) {
	// ⑥ L2 缓存读
	if a, ok := s.cacheGetDetail(id); ok {
		return a, nil
	}
	// Cache Miss → 读 DB 并回填
	article, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	s.cacheSetDetail(article)
	return article, nil
}

func (s *ArticleService) Create(a *model.Article) error {
	if a.Title == "" || a.Content == "" {
		return errors.New("title and content are required")
	}
	// 自动生成 slug（适配器注入时生效，否则保持传入值不变）
	if a.Slug == "" && s.slugGen != nil {
		a.Slug = s.slugGen.Generate(a.Title)
	}
	// 兜底：若 slug 为空（如纯中文标题过滤后无 ascii），用标题 unicode + 时间戳保证非空
	if a.Slug == "" {
		a.Slug = fmt.Sprintf("%s-%d",
			strings.ToLower(strings.ReplaceAll(a.Title, " ", "-")),
			time.Now().Unix(),
		)
	}
	if err := s.repo.Create(a); err != nil {
		return err
	}
	s.cacheSetDetail(a)    // 新文章回填详情缓存
	s.cacheDelList()       // 列表缓存失效（精确前缀删除替代 FlushAll）
	// P1-3: 写后同步分类文章数
	if s.catRepo != nil {
		go s.syncCatCount(a.Category)
	}
	return nil
}

func (s *ArticleService) Update(id uint, a *model.Article) error {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	a.ID = existing.ID
	if err := s.repo.Update(a); err != nil {
		return err
	}
	// ⑥ 写操作主动失效：文章详情 + 列表
	s.cacheDelDetail(id)
	s.cacheDelList()
	return nil
}

func (s *ArticleService) Delete(id uint) error {
	// 删除前获取分类名以同步计数
	var catName string
	if s.catRepo != nil {
		old, err := s.repo.GetByID(id)
		if err == nil {
			catName = old.Category
		}
	}
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	s.cacheDelDetail(id)
	s.cacheDelList()
	if catName != "" {
		go s.syncCatCount(catName)
	}
	return nil
}

func (s *ArticleService) IncrView(id uint) error {
	return s.repo.IncrView(id)
}
