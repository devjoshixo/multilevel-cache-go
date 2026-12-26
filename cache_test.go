package cache

import "testing"

func TestLRU_MissOnEmpty(t *testing.T) {
	c := NewLRUCache(3)

	val, ok := c.Get("missing")
	if ok || val != nil {
		t.Fatalf("Get(missing) = (%v, %v), want (nil, false)", val, ok)
	}
}

func TestLRU_PutAndGet(t *testing.T) {
	c := NewLRUCache(3)

	c.Put("a", 1)
	c.Put("b", "two")
	c.Put("c", nil)

	tests := []struct {
		key     string
		wantVal any
		wantOK  bool
	}{
		{key: "a", wantVal: 1, wantOK: true},
		{key: "b", wantVal: "two", wantOK: true},
		{key: "c", wantVal: nil, wantOK: true},
		{key: "d", wantVal: nil, wantOK: false},
	}

	for _, tc := range tests {
		gotVal, gotOK := c.Get(tc.key)
		if gotOK != tc.wantOK || gotVal != tc.wantVal {
			t.Errorf("Get(%q) = (%v, %v), want (%v, %v)", tc.key, gotVal, gotOK, tc.wantVal, tc.wantOK)
		}
	}
}

func TestLRU_EvictsLeastRecentlyUsed(t *testing.T) {
	c := NewLRUCache(2)

	c.Put("a", 1)
	c.Put("b", 2)

	// Access "a" so "b" becomes the least recently used.
	if val, ok := c.Get("a"); !ok || val != 1 {
		t.Fatalf("Get(a) = (%v, %v), want (1, true)", val, ok)
	}

	// Inserting "c" must evict "b", keeping "a" and "c".
	c.Put("c", 3)

	if val, ok := c.Get("b"); ok || val != nil {
		t.Errorf("Get(b) after eviction = (%v, %v), want (nil, false)", val, ok)
	}
	if val, ok := c.Get("a"); !ok || val != 1 {
		t.Errorf("Get(a) = (%v, %v), want (1, true)", val, ok)
	}
	if val, ok := c.Get("c"); !ok || val != 3 {
		t.Errorf("Get(c) = (%v, %v), want (3, true)", val, ok)
	}
}

func TestLRU_UpdateRefreshesRecency(t *testing.T) {
	c := NewLRUCache(2)

	c.Put("a", 1)
	c.Put("b", 2)

	// Updating "a" should refresh its recency and overwrite its value,
	// making "b" the least recently used.
	c.Put("a", 10)
	c.Put("c", 3)

	if val, ok := c.Get("b"); ok || val != nil {
		t.Errorf("Get(b) after eviction = (%v, %v), want (nil, false)", val, ok)
	}
	if val, ok := c.Get("a"); !ok || val != 10 {
		t.Errorf("Get(a) = (%v, %v), want (10, true)", val, ok)
	}
	if val, ok := c.Get("c"); !ok || val != 3 {
		t.Errorf("Get(c) = (%v, %v), want (3, true)", val, ok)
	}
}

func TestLRU_ZeroCapacityNoPanic(t *testing.T) {
	for _, capVal := range []int{0, -1} {
		c := NewLRUCache(capVal)
		c.Put("a", 1)
		if val, ok := c.Get("a"); ok || val != nil {
			t.Errorf("cap=%d: Get(a) = (%v, %v), want (nil, false)", capVal, val, ok)
		}
	}
}
