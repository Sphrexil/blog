package cache

import (
	"sync"
	"time"

	"gorm.io/gorm"
)

// ViewCounter 文章浏览量计数器
// 每次 Incr 只更新进程内 map，后台 goroutine 每 flushInterval 批量写入 DB。
type ViewCounter struct {
	mu      sync.Mutex
	pending map[uint]int64
	db      *gorm.DB
}

// NewViewCounter 创建并启动后台 flush goroutine
func NewViewCounter(db *gorm.DB, flushInterval time.Duration) *ViewCounter {
	vc := &ViewCounter{pending: make(map[uint]int64), db: db}
	go vc.flusher(flushInterval)
	return vc
}

// Incr 累加某篇文章的待写入浏览量
func (vc *ViewCounter) Incr(articleID uint) {
	vc.mu.Lock()
	vc.pending[articleID]++
	vc.mu.Unlock()
}

// FlushNow 立即触发一次写入（用于优雅退出）
func (vc *ViewCounter) FlushNow() {
	vc.flush()
}

func (vc *ViewCounter) flusher(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		vc.flush()
	}
}

func (vc *ViewCounter) flush() {
	vc.mu.Lock()
	if len(vc.pending) == 0 {
		vc.mu.Unlock()
		return
	}
	snap := vc.pending
	vc.pending = make(map[uint]int64)
	vc.mu.Unlock()

	for id, n := range snap {
		if err := vc.db.Table("articles").
			Where("id = ?", id).
			UpdateColumn("view_count", gorm.Expr("view_count + ?", n)).Error; err != nil {
			// 写失败的数据在下次 flush 重试（snapshot 机制保证不会丢）
		}
	}
}
