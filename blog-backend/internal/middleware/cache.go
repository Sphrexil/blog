package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/errcode"
)

// cacheEntry 缓存的响应条目
type cacheEntry struct {
	// StatusCode 原始 HTTP 状态码
	StatusCode int
	// HeaderKV 已写入的响应头（Content-Type、Date 等由 Gin runtime 注入时覆盖）
	HeaderKV map[string]string
	// Body 已序列化的响应体
	Body string
	// Expires 过期时间
	Expires time.Time
}

func (e *cacheEntry) isFresh() bool {
	return time.Now().Before(e.Expires)
}

// cacheWriter 包裹 gin.ResponseWriter，拦截 Write/WriteHeader 以便回放
type cacheWriter struct {
	gin.ResponseWriter
	body  []byte
	code  int
	once  sync.Once // 保证 buf → header → body 按序触发
}

func (w *cacheWriter) Write(b []byte) (int, error) {
	w.once.Do(func() {
		if w.code == 0 {
			w.code = 200
		}
		// 回放 Status 和 Header 给客户端
		w.ResponseWriter.WriteHeader(w.code)
		for k, v := range w.ResponseWriter.Header() {
			for _, vv := range v {
				w.Header().Add(k, vv)
			}
		}
	})
	if w.code >= 400 {
		// 4xx/5xx body 不进入缓存，直接透传
		return w.ResponseWriter.Write(b)
	}
	w.body = append(w.body, b...)
	return len(b), nil
}

func (w *cacheWriter) WriteHeader(code int) {
	w.code = code
}

// HTTPCache 返回 gin 响应缓存中间件（L1，5 分钟 TTL）
//
// 只缓存 GET 请求且状态码为 200 的响应；POST/PUT/DELETE 及错误状态码不缓存。
// 缓存 key = method + clean path（包含 query 参数）。
//
// 业务层（Service / repository）仍需自行维护缓存失效；本层是透明的cdn-like加速。
func HTTPCache(store cache.Store, ttl time.Duration) gin.HandlerFunc {
	if store == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodGet {
			c.Next()
			return
		}
		key := httpCacheKey(c)
		// 尝试从缓存命中
		if v, ok := store.Get(key); ok {
			if entry, ok := v.(*cacheEntry); ok && entry.isFresh() {
				writeCacheEntry(c.Writer, entry)
				c.Abort()
				return
			}
		}
		// 缓存未命中：用 bodyCapture 捕获 handler 响应
		w := &cacheWriter{ResponseWriter: c.Writer, code: c.Writer.Status()}
		c.Writer = w
		c.Next()
		// handler 执行完毕，将响应写入 ristretto
		if w.code >= 200 && w.code < 300 && w.body != nil {
			headerKV := make(map[string]string, len(c.Writer.Header()))
			for k, v := range c.Writer.Header() {
				if len(v) > 0 {
					headerKV[k] = v[0]
				}
			}
			entry := &cacheEntry{
				StatusCode: w.code,
				HeaderKV:   headerKV,
				Body:       string(w.body),
				Expires:    time.Now().Add(ttl),
			}
			_ = store.Set(key, entry, ttl)
		}
	}
}

// httpCacheKey 生成 HTTP 响应缓存 Key（method + path + query）
func httpCacheKey(c *gin.Context) string {
	return "http:" + strings.ToUpper(c.Request.Method) + ":" + c.Request.URL.Path + "?" + c.Request.URL.RawQuery
}

// Invalidator 包装 Store，提供额外的统计失效方法
type Invalidator struct {
	Store cache.Store
}

// InvalidateByPrefix 删除所有匹配前缀的缓存条目（精确前缀匹配）
func (inv *Invalidator) InvalidateByPrefix(prefix string) {
	if inv.Store == nil {
		return
	}
	inv.Store.DelByPrefix(prefix)
}

// InvalidateAll 全量清除缓存（冷启动 / 配置变更时使用）
func (inv *Invalidator) InvalidateAll() {
	if inv.Store == nil {
		return
	}
	inv.Store.FlushAll()
}

// writeCacheEntry 将缓存条目写入 gin.ResponseWriter
func writeCacheEntry(w gin.ResponseWriter, entry *cacheEntry) {
	for k, v := range entry.HeaderKV {
		w.Header().Set(k, v)
	}
	w.Header().Set("X-Cache", "HIT")
	w.WriteHeader(entry.StatusCode)
	_, _ = w.Write([]byte(entry.Body))
}

// EscapedJSONError 返回已格式化的错误响应，跳过缓存
func EscapedJSONError(code int, msg string) gin.H {
	if msg == "" {
		msg = errcode.InternalError
	}
	return gin.H{"code": code, "message": msg}
}
