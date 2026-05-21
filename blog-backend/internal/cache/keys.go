package cache

import "fmt"

// ── 缓存 Key 命名空间常量 ──────────────────────────────────────────────────

const (
	PfxArticleList   = "articles:list"
	PfxArticleDetail = "article:detail"
	PfxCommentList   = "article:comments"
	KeySiteStats     = "site:stats"
	KeyNamesPool     = "names:pool"
	PfxViewPending   = "view:pending"
)

// ── Key 格式化 ─────────────────────────────────────────────────────────────

// ArticleListKey 文章列表页 key
// page, limit 参数参与 key 以确保分页隔离
func ArticleListKey(page, limit int, category, query string) string {
	return fmt.Sprintf("%s:p%d:l%d:c%s:q%s", PfxArticleList, page, limit, category, query)
}

// ArticleDetailKey 文章详情 key
func ArticleDetailKey(id uint) string {
	return fmt.Sprintf("%s:%d", PfxArticleDetail, id)
}

// CommentListKey 文章评论列表 key（prefix = articles:comments:{articleID}）
func CommentListKey(articleID uint, page int) string {
	return fmt.Sprintf("%s:%d:p%d", PfxCommentList, articleID, page)
}
