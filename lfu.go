package cache

import (
	"container/list"
)

type lfuentry struct {
	key   string
	value any
	freq  int
}

type LFU struct {
	capacity int
	minFreq  int
	items    map[string]*list.Element
	freqs    map[int]*list.List
}

func NewLFUCache(capacity int) *LFU {
	return &LFU{capacity: capacity, minFreq: 0, items: make(map[string]*list.Element), freqs: make(map[int]*list.List)}
}

func (c *LFU) touch(elem *list.Element) {
	oldFreq := elem.Value.(*lfuentry).freq
	elem.Value.(*lfuentry).freq++
	c.freqs[oldFreq].Remove(elem)
	if c.freqs[elem.Value.(*lfuentry).freq] == nil {
		c.freqs[elem.Value.(*lfuentry).freq] = list.New()
	}
	newNode := c.freqs[elem.Value.(*lfuentry).freq].PushFront(elem.Value.(*lfuentry))
	c.items[elem.Value.(*lfuentry).key] = newNode

	//finishing the freq map if empty after promotion and minFreq++ to avoid null pointer
	if c.freqs[oldFreq].Len() == 0 {
		delete(c.freqs, oldFreq)
		if oldFreq == c.minFreq {
			c.minFreq++
		}
	}
}

func (c *LFU) Put(key string, value any) {
	if c.capacity <= 0 {
		return
	}
	if item, exists := c.items[key]; exists {
		item.Value.(*lfuentry).value = value
		c.touch(item)
	} else {
		if c.capacity == len(c.items) {
			back := c.freqs[c.minFreq].Back()
			c.freqs[c.minFreq].Remove(back)
			delete(c.items, back.Value.(*lfuentry).key)
		}
		c.minFreq = 1
		if c.freqs[1] == nil {
			c.freqs[1] = list.New()
		}
		newNode := c.freqs[c.minFreq].PushFront(&lfuentry{key: key, value: value, freq: 1})
		c.items[key] = newNode
	}
}

func (c *LFU) Get(key string) (any, bool) {
	if item, exists := c.items[key]; exists {
		c.touch(item)
		return item.Value.(*lfuentry).value, true
	} else {
		return nil, false
	}
}
