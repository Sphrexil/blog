package adapter

import "sync"

// IdempotentCreate 幂等创建适配器
// 同一 key 并发调⽤时，仅第⼀次执⾏ fn，其余等待并复⽤同⼀结果。
type IdempotentCreate interface {
	Do(key string, fn func() (any, error)) (any, error)
}

type inFlightDedup struct {
	mu   sync.Mutex
	infl map[string]*callSlot
}

type callSlot struct {
	wg   sync.WaitGroup
	val  any
	err  error
	done bool
}

func NewInFlightDedup() *inFlightDedup {
	return &inFlightDedup{infl: make(map[string]*callSlot)}
}

func (d *inFlightDedup) Do(key string, fn func() (any, error)) (any, error) {
	d.mu.Lock()
	slot, exists := d.infl[key]
	if exists {
		d.mu.Unlock()
		slot.wg.Wait()
		return slot.val, slot.err
	}
	slot = &callSlot{}
	slot.wg.Add(1)
	d.infl[key] = slot
	d.mu.Unlock()

	slot.val, slot.err = fn()
	slot.done = true
	slot.wg.Done()

	d.mu.Lock()
	delete(d.infl, key)
	d.mu.Unlock()
	return slot.val, slot.err
}
