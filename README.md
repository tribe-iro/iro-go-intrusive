# iro-go-intrusive

A zero-allocation intrusive doubly-linked list for Go 1.26+ systems code.

If you're not sure you need an intrusive list, you don't.

Misuse can corrupt memory in release builds; use debug tag + race + checkptr in CI.

Two public packages:
- `pro`: low-level intrusive API, not internally synchronized.
- `easy`: ergonomic wrappers; `Deque`, `Queue`, `SyncDeque`, `SyncQueue`.

## Why this exists

Standard approaches to managing collections of objects each have structural costs:

- **`container/list`** allocates a wrapper `Element` per node (one allocation per insert) and requires a type assertion on every access.
- **Slice-based collections** give O(1) append but O(n) removal by pointer — you have to scan to find the element.
- **Intrusive lists** embed the linkage in the object itself. Insertion, removal, and move are all O(1) by pointer with zero allocations, and an object can belong to multiple lists simultaneously through separate hook fields.

This library provides:

- O(1) insert, remove, move — by object pointer, no search
- Zero steady-state allocations for all core operations
- Multi-list membership via multiple named `pro.Hook` fields
- Type-safe generic API over `*T`

## When to use which package

Use `easy` unless you need multi-list membership or positional operations relative to arbitrary marks in the `pro` API. `easy` wraps `pro` with a thin layer (typically single-digit to low-double-digit nanoseconds per operation, workload dependent) and provides `SyncDeque`/`SyncQueue` for mutex-protected access.

Use `pro` when you need:
- Multiple hook fields per struct (multi-list membership)
- Direct cursor/iterator control
- Minimal wrapper overhead

Both packages share the same underlying engine and have identical allocation behavior (zero).

## Ergonomic API (`easy`)

For common FIFO/deque patterns, use `iro-go-intrusive/easy`.

```go
type item struct {
    id   int
    hook pro.Hook
}

func itemHook(x *item) *pro.Hook { return &x.hook }

spec := easy.NewSpec(itemHook)  // resolves hook offset once
q := spec.SyncQueue()           // mutex-protected FIFO

q.Enqueue(&item{id: 1})
x := q.Dequeue()
_ = x
```

`Spec` resolves the hook offset once and builds any number of independent lists from it:

```go
s := easy.NewSpec(itemHook)
idle := s.Deque()       // unsynchronized deque
work := s.SyncQueue()   // mutex-protected FIFO
```

All `easy` values must be created by constructors or spec builders; zero values panic on use.

### Deque

`Deque` is a double-ended queue: `PushFront`, `PushBack`, `PopFront`, `PopBack`, plus O(1) `Remove` by pointer, `InsertBefore`/`InsertAfter` for positional insertion, and `IsLinked` to test membership.

```go
d := easy.NewDeque(itemHook)
d.PushBack(x)
d.Remove(x)         // O(1) by pointer
d.InsertAfter(y, z)  // insert z after y
```

Iteration:

```go
for x := range d.All() { ... }       // forward
for x := range d.Backward() { ... }  // reverse
for x := range d.Drain() { ... }     // consuming (pops from front)
```

Predicate removal:

```go
d.RemoveIf(func(x *item) bool { return x.stale })
```

### Queue

`Queue` is a FIFO subset of `Deque`: `Enqueue`, `Dequeue`, `Peek`, `Remove`, `IsLinked`, `Drain`.

```go
q := easy.NewQueue(itemHook)
q.Enqueue(x)
q.Remove(x)  // O(1) cancel by pointer
y := q.Dequeue()
```

### SyncDeque / SyncQueue

Mutex-protected versions of `Deque` and `Queue`. Every method acquires and releases the internal mutex. Methods that return `*T` pointers (`Front`, `Back`, `Peek`) return references to elements that remain in the collection — concurrent access to the element's fields requires separate synchronization.

```go
sq := easy.NewSyncQueue(itemHook)
sq.Enqueue(x)
sq.Remove(x)
y := sq.Dequeue()
```

For compound operations under a single lock hold:

```go
sq.WithLock(func(q *easy.Queue[item]) {
    if q.Peek() != nil {
        q.Dequeue()
    }
})
```

Locked drain (holds mutex for the entire drain, calls fn per element):

```go
sq.DrainAll(func(x *item) {
    x.Close()
})
```

## Low-level API (`pro`)

### List

```go
type conn struct {
    id         int
    idleHook   pro.Hook  // membership in idle list
    activeHook pro.Hook  // membership in active list
}

idle   := pro.NewList(func(c *conn) *pro.Hook { return &c.idleHook })
active := pro.NewList(func(c *conn) *pro.Hook { return &c.activeHook })

idle.PushBack(c)
idle.Remove(c)
active.PushBack(c)
```

Full method set: `Len`, `Empty`, `Front`, `Back`, `PushFront`, `PushBack`, `PopFront`, `PopBack`, `InsertBefore`, `InsertAfter`, `Remove`, `MoveToFront`, `MoveToBack`, `IsLinked`, `Clear`, `RemoveIf`.

### Iteration

Three traversal modes, all zero-allocation:

```go
// iter.Seq (range-over-func) — do not mutate during iteration
for x := range l.All() { ... }
for x := range l.Backward() { ... }

// Iterator — manual advance, do not mutate during iteration
it := l.Iter()
for it.Next() {
    x := it.Value()
}

// Cursor — supports removing the current element during traversal
c := l.Cursor()
for c.Next() {
    if shouldRemove(c.Value()) {
        c.Remove()
    }
}
```

Cursor safety: only the current element may be removed via `c.Remove()`. Removing non-current elements from the list during cursor traversal is undefined behavior.

## Canonical locking patterns

Single-lock state machine:

```go
type queue struct {
    mu sync.Mutex
    l  *pro.List[item]
}

func (q *queue) push(x *item) {
    q.mu.Lock()
    q.l.PushBack(x)
    q.mu.Unlock()
}
```

Sharded queues:

```go
idx := hash(key) & (numShards - 1)
shards[idx].mu.Lock()
shards[idx].l.PushBack(x)
shards[idx].mu.Unlock()
```

Lock ordering for cross-list moves:

```go
// acquire locks in deterministic order (e.g. lower shard index first)
```

## Debug mode

Enable misuse checks:

```bash
go test -tags=iro_pro_debug ./...
```

The debug build catches:
- Double insert (inserting an already-linked hook)
- Wrong-list remove/move (operating on a list that doesn't own the hook)
- Corrupt linked-hook state (e.g. nil/poisoned links while marked linked)
- Stale owner state

Debug mode uses per-list mutexes for its internal bookkeeping. A global map tracks hook-to-list ownership for cross-list misuse detection.
Removed hooks are poisoned for diagnostics and may be reinserted.

Debug mode does not enforce cursor exclusivity — removing non-current elements during an active cursor traversal is undefined behavior in both release and debug builds.

## Benchmarks

All comparison benchmarks live in `tests/bench_test.go`.
The connection-pool benchmark runs pro, easy, `container/list`, and slice variants side by side using the same deterministic RNG seed so they make identical decisions.
Microbenchmarks include only the implementations relevant to each operation.

```bash
go test ./... -run=^$ -bench=. -benchmem
```

### Microbenchmarks

Isolate the per-operation cost of a single list primitive. They intentionally magnify wrapper and offset-arithmetic overhead — the connection pool benchmark below is the representative comparison.

**MoveToFront/MoveToBack** — move a known element to front then back, N=4096 elements.

| impl | time ratio vs pro (lower is faster) | extra allocs/op vs pro |
|---|---|---|
| pro | 1.00x | baseline |
| easy | ~1.00x | +0 |
| container/list | ~0.50x | +0 |

`container/list` is faster here because it operates directly on `*Element` pointers without offset arithmetic. This is the one benchmark where `container/list` wins — it measures raw pointer-chase speed in isolation, not a realistic workload.

**RemoveMiddle** — remove a known element by pointer then re-insert, N=4096.

| impl | time ratio vs pro (lower is faster) | extra allocs/op vs pro |
|---|---|---|
| pro | 1.00x | baseline |
| easy | ~1.36x | +0 |
| container/list | ~6.4x | +1 |
| slice scan | ~220x | +0 |

This is the structural advantage of intrusive lists: removing a known element by pointer is O(1). `container/list` must allocate a new `Element` on re-insert. The slice approach must scan to find the element (O(n)).

**PushPop** — pop front then push back, single element. Measures per-layer overhead.

| impl | time ratio vs pro (lower is faster) | extra allocs/op vs pro |
|---|---|---|
| pro | 1.00x | baseline |
| easy Deque | ~1.41x | +0 |
| easy Queue | ~1.51x | +0 |
| easy SyncQueue | ~5.13x | +0 |

Queue is slower than Deque because it routes through an extra wrapper layer. SyncQueue is dominated by mutex lock/unlock.

### Connection pool benchmark

The representative benchmark. Models a connection pool state machine with three operation classes:

- **Fast path (90%)**: acquire idle→active, release active→idle. Each transition touches two lists (state list + per-shard index), exercising the multi-list cost real pools pay.
- **Eviction (8%)**: scan idle list from the cold end, inspect up to 64 candidates, skip pinned connections, remove stale ones from both idle and shard lists. Exercises cursor-based iteration with conditional removal.
- **Health check (2%)**: scan active list for stuck connections, move to closing.

Results at two pool sizes:

| N=1,000 | time ratio vs pro (lower is faster) | extra allocs/op vs pro |
|---|---|---|
| pro | 1.00x | baseline |
| easy | ~0.99x | +0 |
| container/list | ~1.47x | +1 |
| slice scan | ~1.79x | +0 |

| N=50,000 | time ratio vs pro (lower is faster) | extra allocs/op vs pro |
|---|---|---|
| pro | 1.00x | baseline |
| easy | ~1.08x | +0 |
| container/list | ~1.84x | +1 |
| slice scan | ~169x | +0 |

At small pool sizes all four approaches are usable. At large pool sizes, slice scan collapses (O(n) removal dominates), container/list pays per-element allocation overhead, and pro/easy remain flat. The easy wrapper adds minimal overhead (roughly 0-10% in representative runs) because the wrapper cost is amortized across the multi-list operations in each iteration.

## CI recommendations

```bash
go test ./... -count=1
go test ./... -tags=iro_pro_debug -count=1
go test ./... -race -count=1
go test ./... -gcflags=all=-d=checkptr=2 -count=1
# Optional: compare behavior with Green Tea GC disabled.
GOEXPERIMENT=nogreenteagc go test ./... -count=1
go test ./pro -run=^$ -fuzz=Fuzz -fuzztime=30s
go test ./... -run=^$ -bench=. -benchmem
```
