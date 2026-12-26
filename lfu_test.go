package cache

import "testing"

func TestLFU_MissOnEmpty(t *testing.T) {
	c := NewLFUCache(2)
	if v, ok := c.Get("missing"); ok || v != nil {
		t.Fatalf("Get(missing) = (%v, %v), want (nil, false)", v, ok)
	}
}

func TestLFU_PutAndGet(t *testing.T) {
	c := NewLFUCache(2)
	c.Put("a", 1)
	c.Put("b", "two")

	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%v, %v), want (1, true)", v, ok)
	}
	if v, ok := c.Get("b"); !ok || v != "two" {
		t.Fatalf("Get(b) = (%v, %v), want (two, true)", v, ok)
	}
	if v, ok := c.Get("c"); ok || v != nil {
		t.Fatalf("Get(c) = (%v, %v), want (nil, false)", v, ok)
	}
}

func TestLFU_EvictsLowestFrequency(t *testing.T) {
	c := NewLFUCache(2)
	c.Put("a", 1)
	c.Put("b", 2)

	if _, ok := c.Get("a"); !ok {
		t.Fatal("expected Get(a) hit")
	}

	c.Put("c", 3)

	if v, ok := c.Get("b"); ok || v != nil {
		t.Fatalf("expected b to be evicted, got (%v, %v)", v, ok)
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%v, %v), want (1, true)", v, ok)
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Fatalf("Get(c) = (%v, %v), want (3, true)", v, ok)
	}
}

func TestLFU_TieBreakByLRU(t *testing.T) {
	t.Run("freq_1", func(t *testing.T) {
		c := NewLFUCache(2)
		c.Put("a", 1)
		c.Put("b", 2)

		c.Put("c", 3)

		if _, ok := c.Get("a"); ok {
			t.Fatal("expected LRU key a to be evicted")
		}
		if v, ok := c.Get("b"); !ok || v != 2 {
			t.Fatalf("Get(b) = (%v, %v), want (2, true)", v, ok)
		}
		if v, ok := c.Get("c"); !ok || v != 3 {
			t.Fatalf("Get(c) = (%v, %v), want (3, true)", v, ok)
		}
	})

	t.Run("freq_gt_1", func(t *testing.T) {
		c := NewLFUCache(2)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Get("a") // freq(a)=2, LRU in freq 2
		c.Get("b") // freq(b)=2, MRU in freq 2

		c.Put("c", 3)

		if _, ok := c.Get("a"); ok {
			t.Fatal("expected LRU key a in freq 2 to be evicted")
		}
		if v, ok := c.Get("b"); !ok || v != 2 {
			t.Fatalf("Get(b) = (%v, %v), want (2, true)", v, ok)
		}
		if v, ok := c.Get("c"); !ok || v != 3 {
			t.Fatalf("Get(c) = (%v, %v), want (3, true)", v, ok)
		}
	})
}

func TestLFU_MinFreqBumpsAndResetsOnNewInsert(t *testing.T) {
	c := NewLFUCache(2)
	c.Put("a", 1)
	c.Put("b", 2)

	c.Get("a") // freq(a)=2, minFreq=1
	c.Get("b") // freq(b)=2, minFreq bumps to 2
	c.Get("a") // freq(a)=3, minFreq stays 2

	// Evicts b (freq 2), inserts c (freq 1), resets minFreq to 1.
	c.Put("c", 3)
	if _, ok := c.Get("b"); ok {
		t.Fatal("expected b to be evicted")
	}

	// Evicts c (freq 1), NOT a (freq 3), proving minFreq reset to 1.
	c.Put("d", 4)
	if _, ok := c.Get("c"); ok {
		t.Fatal("expected c to be evicted after minFreq reset to 1")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%v, %v), want (1, true)", v, ok)
	}
	if v, ok := c.Get("d"); !ok || v != 4 {
		t.Fatalf("Get(d) = (%v, %v), want (4, true)", v, ok)
	}
}

func TestLFU_UpdateExistingKeyValueAndFreq(t *testing.T) {
	c := NewLFUCache(2)
	c.Put("a", 1)
	c.Put("b", 2)

	c.Put("a", 10) // updates value and bumps freq(a) to 2
	c.Put("c", 3)  // should evict b (freq 1)

	if _, ok := c.Get("b"); ok {
		t.Fatal("expected b to be evicted after a's Put bumped its frequency")
	}
	if v, ok := c.Get("a"); !ok || v != 10 {
		t.Fatalf("Get(a) = (%v, %v), want (10, true)", v, ok)
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Fatalf("Get(c) = (%v, %v), want (3, true)", v, ok)
	}
}

func TestLFU_ZeroCapacityNoPanic(t *testing.T) {
	c := NewLFUCache(0)
	c.Put("a", 1)
	if v, ok := c.Get("a"); ok || v != nil {
		t.Fatalf("Get(a) = (%v, %v), want (nil, false)", v, ok)
	}
}
