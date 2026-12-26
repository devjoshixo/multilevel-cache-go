package cache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMultiLevel_MissOnEmpty(t *testing.T) {
	mlc := NewMultiLevelCache(NewLRUCache(1), NewLFUCache(2))
	if val, ok := mlc.Get("missing"); ok || val != nil {
		t.Fatalf("expected miss (nil, false), got (%v, %v)", val, ok)
	}
}

func TestMultiLevel_EvictL1HitsL2AndPromotes(t *testing.T) {
	l1 := NewLRUCache(1)
	l2 := NewLFUCache(2)
	mlc := NewMultiLevelCache(l1, l2)

	mlc.Put("A", 1)
	mlc.Put("B", 2) // L1 evicts A, keeps B; L2 has A and B

	if _, ok := l1.Get("A"); ok {
		t.Fatal("expected A to be evicted from L1")
	}

	val, ok := mlc.Get("A") // hits L2, promotes A back to L1
	if !ok || val != 1 {
		t.Fatalf("expected (1, true), got (%v, %v)", val, ok)
	}

	if v1, ok1 := l1.Get("A"); !ok1 || v1 != 1 {
		t.Fatalf("expected A promoted to L1, got (%v, %v)", v1, ok1)
	}
}

func TestMultiLevel_ThreeLevelsPromotion(t *testing.T) {
	l1 := NewLRUCache(1)
	l2 := NewLFUCache(2)
	l3 := NewLFUCache(3)
	mlc := NewMultiLevelCache(l1, l2, l3)

	mlc.Put("A", 10)
	mlc.Put("B", 20)
	mlc.Put("C", 30) // L1=[C], L2=[B,C] (A evicted from L2), L3=[A,B,C]

	if _, ok := l1.Get("A"); ok {
		t.Fatal("expected A evicted from L1")
	}
	if _, ok := l2.Get("A"); ok {
		t.Fatal("expected A evicted from L2")
	}

	val, ok := mlc.Get("A") // hits L3, promotes to L1 and L2
	if !ok || val != 10 {
		t.Fatalf("expected (10, true), got (%v, %v)", val, ok)
	}

	if v1, ok1 := l1.Get("A"); !ok1 || v1 != 10 {
		t.Fatalf("expected A promoted to L1, got (%v, %v)", v1, ok1)
	}
	if v2, ok2 := l2.Get("A"); !ok2 || v2 != 10 {
		t.Fatalf("expected A promoted to L2, got (%v, %v)", v2, ok2)
	}
}

func TestMultiLevel_ConcurrentRace(t *testing.T) {
	mlc := NewMultiLevelCache(NewLRUCache(4), NewLFUCache(8), NewLFUCache(16))

	var wg sync.WaitGroup
	for g := range 16 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 100 {
				k := fmt.Sprintf("k-%d", (id+i)%12)
				mlc.Put(k, id*100+i)
				mlc.Get(k)
			}
		}(g)
	}
	wg.Wait()
}

func TestMultiLevel_StatsAndConcurrentFetch(t *testing.T) {
	mlc := NewMultiLevelCache(NewLRUCache(1), NewLFUCache(2))

	mlc.Put("A", 1)
	mlc.Put("B", 2) // L1=[B], L2=[A, B]

	mlc.Get("A") // miss L1, hit L2 -> promotes A to L1
	mlc.Get("A") // hit L1
	mlc.Get("Z") // miss L1, miss L2

	s := mlc.Stats()
	if s[0].Hits != 1 || s[0].Misses != 2 {
		t.Fatalf("L1 stats = %+v, want {Hits:1 Misses:2}", s[0])
	}
	if s[1].Hits != 1 || s[1].Misses != 1 {
		t.Fatalf("L2 stats = %+v, want {Hits:1 Misses:1}", s[1])
	}

	// Mutating returned snapshot must not corrupt internal stats.
	s[0].Hits = 999
	if mlc.Stats()[0].Hits != 1 {
		t.Fatal("Stats() returned internal slice instead of copy")
	}

	// Concurrent reads/writes while fetching Stats() 3 times.
	live := NewMultiLevelCache(NewLRUCache(4), NewLFUCache(8))
	done := make(chan struct{})
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-done:
					return
				default:
					k := fmt.Sprintf("k-%d", (id+i)%12)
					live.Put(k, i)
					live.Get(k)
				}
			}
		}(g)
	}

	for snap := 1; snap <= 3; snap++ {
		time.Sleep(15 * time.Millisecond)
		t.Logf("snapshot %d: %+v", snap, live.Stats())
	}
	close(done)
	wg.Wait()
}
