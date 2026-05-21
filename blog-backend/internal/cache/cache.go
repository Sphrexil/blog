package cache

import (
	"strings"
	"sync"
	"time"

	"github.com/dgraph-io/ristretto"
)

// Store 缓存统一接口
type Store interface {
	Get(key string) (any, bool)
	Set(key string, val any, ttl time.Duration) bool
	Del(key string)
	DelByPrefix(prefix string) // 精确删除匹配前缀的所有 key（替代全量 FlushAll）
	FlushAll()
}

// ── ristretto 实现 ──

type ristrettoStore struct {
	r *ristretto.Cache
	mu       sync.Mutex
	keyList  []string // 侧边 key 列表，供 DelByPrefix 精确匹配
}

// New 创建 ristretto 缓存实例
func New() (Store, error) {
	c, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e5,        // 跟踪 10 万个 key 的频率
		MaxCost:     100 << 20,  // 最大 100 MB
		BufferItems: 64,
	})
	if err != nil {
		return nil, err
	}
	return &ristrettoStore{r: c}, nil
}

func (s *ristrettoStore) Get(key string) (any, bool) {
	return s.r.Get(key)
}

func (s *ristrettoStore) Set(key string, val any, ttl time.Duration) bool {
	s.trackKey(key)
	cost := int64(1)
	return s.r.SetWithTTL(key, val, cost, ttl)
}

// trackKey 确保 keyList 中存在 key（不重复登记）
func (s *ristrettoStore) trackKey(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range s.keyList {
		if k == key {
			return
		}
	}
	s.keyList = append(s.keyList, key)
}

func (s *ristrettoStore) Del(key string) {
	s.r.Del(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keyList = removeFromKeyList(s.keyList, key)
}

// removeFromKeyList 从 keyList 中移除指定 key（无锁版本，调用方已持 mu）
func removeFromKeyList(list []string, key string) []string {
	out := list[:0]
	for _, k := range list {
		if k != key {
			out = append(out, k)
		}
	}
	return out
}

func (s *ristrettoStore) DelByPrefix(prefix string) {
	s.mu.Lock()
	if len(s.keyList) == 0 {
		s.mu.Unlock()
		return
	}
	// 先删除 ristretto 内部 map 中所有匹配前缀的 key（fix bug: 之前只删 keyList）
	for _, k := range s.keyList {
		if strings.HasPrefix(k, prefix) {
			s.r.Del(k)
		}
	}
	// 再压缩 keyList
	write := 0
	for _, k := range s.keyList {
		if !strings.HasPrefix(k, prefix) {
			s.keyList[write] = k
			write++
		}
	}
	s.keyList = s.keyList[:write]
	s.mu.Unlock()
}

func (s *ristrettoStore) FlushAll() {
	s.r.Clear()
	s.mu.Lock()
	s.keyList = nil
	s.mu.Unlock()
}

// ── WalkKeys：遍历所有写入过的 key ──

// KeysIter 遍历缓存中所有 key，cb 返回 true 停止遍历
type KeysIter func(key string) bool

// WalkKeys 遍历注册在内部 keyList 中的所有 key
func WalkKeys(s Store, prefix string, fn KeysIter) {
	rs, ok := s.(*ristrettoStore)
	if !ok {
		return
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for _, k := range rs.keyList {
		if prefix != "" && !strings.HasPrefix(k, prefix) {
			continue
		}
		if fn(k) {
			break
		}
	}
}
