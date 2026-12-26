package cache

import (
	"container/list"
)

type entry struct {
	key string
	val any
}

type LRUCache struct {
	items    map[string]*list.Element
	list     *list.List
	capacity int
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		items:    make(map[string]*list.Element),
		list:     list.New(),
		capacity: capacity,
	}
}

func (c *LRUCache) Put(key string, value any) {
	if c.capacity <= 0 {
		return
	}
	if item, exists := c.items[key]; exists {
		item.Value.(*entry).val = value
		c.list.MoveToFront(item)
	} else {
		if c.capacity == len(c.items) {
			back := c.list.Back()
			c.list.Remove(back)
			delete(c.items, back.Value.(*entry).key)
		}
		newNode := c.list.PushFront(&entry{val: value, key: key})
		c.list.MoveToFront(newNode)
		c.items[key] = newNode

	}
}

func (c *LRUCache) Get(key string) (any, bool) {
	if item, exists := c.items[key]; exists {
		c.list.MoveToFront(item)
		return item.Value.(*entry).val, true
	} else {
		return nil, false
	}
}
