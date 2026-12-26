package cache

import "sync"

type Cache interface {
	Get(key string) (any, bool)
	Put(key string, value any)
}

type LevelStats struct {
	Hits   int64
	Misses int64
}

type MultiLevelCache struct {
	levels []Cache
	stats  []LevelStats
	mu     sync.Mutex
}

func NewMultiLevelCache(levels ...Cache) *MultiLevelCache {
	return &MultiLevelCache{levels: levels, stats: make([]LevelStats, len(levels))}
}

func (mlc *MultiLevelCache) Get(key string) (any, bool) {
	mlc.mu.Lock()
	defer mlc.mu.Unlock()
	for index, cache := range mlc.levels {
		value, exists := cache.Get(key)
		if exists {
			mlc.stats[index].Hits++
			for j := 0; j < index; j++ {
				mlc.levels[j].Put(key, value)
			}
			return value, true
		}
		mlc.stats[index].Misses++
	}
	return nil, false

}

func (mlc *MultiLevelCache) Put(key string, value any) {
	mlc.mu.Lock()
	defer mlc.mu.Unlock()

	for _, cache := range mlc.levels {
		cache.Put(key, value)
	}
}

func (mlc *MultiLevelCache) Stats() []LevelStats {
	mlc.mu.Lock()
	defer mlc.mu.Unlock()

	out := make([]LevelStats, len(mlc.stats))
	copy(out, mlc.stats)
	return out
}
