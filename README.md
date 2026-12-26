# Multi-Level Cache (Go)

In-memory multi-level cache in Go composed of pluggable `Cache` layers (`LRUCache` and `LFU`), with write-through `Put`, upward read promotion, per-level hit/miss telemetry, and mutex synchronization.

## 1. LRU Cache (`cache.go`)

- `LRUCache` pairs a `map[string]*list.Element` with `container/list` for `O(1)` `Get` and `Put`.
- Hits move the element to the front (`MoveToFront`).
- When full (`capacity == len(items)`), `Put` evicts `list.Back()` and deletes its key from `items`. `capacity <= 0` is a safe no-op.

## 2. LFU Cache (`lfu.go`)

- `LFU` tracks `items map[string]*list.Element`, `freqs map[int]*list.List`, and `minFreq`.
- `touch` increments frequency, removes from `freqs[oldFreq]`, inserts at front of `freqs[newFreq]`, updates `items[key]` to the new `*list.Element`, and advances `minFreq` only when `oldFreq == minFreq` empties.
- Evicts `freqs[minFreq].Back()` (LRU tie-break among lowest-frequency keys); new inserts reset `minFreq = 1`.

## 3. Multi-Level Cache (`multi.go`)

- `MultiLevelCache` holds `[]Cache` behind a `Cache` interface (`Get`, `Put`) protected by `sync.Mutex`.
- `Put` writes through to all levels.
- `Get` searches `L0..Ln` in order, increments per-level `Hits`/`Misses`, and promotes a hit from level `index` into `0..index-1`.
- `Stats()` returns a copied `[]LevelStats` slice under `mu.Lock()`.

## Test Results

Run all tests with the Go race detector:

```bash
go test -race -v ./...
```

Observed (`go test -race -v ./...`, `1.104s`):

| Suite | Tests | Result | Notes |
| --- | --- | --- | --- |
| **LRU (`cache_test.go`)** | `5/5` | PASS (`0.00s`) | Miss on empty, `Put`/`Get`, LRU eviction, update refreshes recency, zero-capacity safety |
| **LFU (`lfu_test.go`)** | `6/6` (incl. `2` subtests) | PASS (`0.00s`) | Miss on empty, `Put`/`Get`, lowest-freq eviction, LRU tie-break (`freq == 1` & `freq > 1`), `minFreq` bump/reset, update existing key, zero-capacity safety |
| **Multi-Level (`multi_test.go`)** | `5/5` | PASS (`0.08s`) | Miss on empty, L1 eviction -> L2 hit + promote, 3-level promotion, concurrent `-race`, live `Stats()` snapshots (`1,090 -> 1,903 -> 2,513` L1 hits) |
| **Total** | **`16/16` top-level (`18` incl. subtests)** | **PASS (`1.104s`)** | Zero data races (`-race`) |

### Live Concurrent Stats Snapshots (`TestMultiLevel_StatsAndConcurrentFetch`)

| Snapshot | L1 (`Hits` / `Misses`) | L2 (`Hits` / `Misses`) |
| --- | --- | --- |
| `1` | `1090` / `36` | `24` / `12` |
| `2` | `1903` / `61` | `42` / `19` |
| `3` | `2513` / `78` | `52` / `26` |
