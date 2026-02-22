package tests

import (
	"container/list"
	"math/rand"
	"strconv"
	"sync"
	"testing"

	"iro-go-intrusive/easy"
	"iro-go-intrusive/pro"
)

// benchConn models a pooled connection with multi-list membership.
// It carries both intrusive hooks (for pro/easy) and *list.Element pointers
// (for container/list) so all four implementations operate on the same struct.
type benchConn struct {
	id       int
	shard    uint8
	state    uint8
	lastUsed int64
	pinned   bool

	idleHook, activeHook, shardHook, closingHook pro.Hook

	idleElem, activeElem, shardElem, closingElem *list.Element
}

const (
	benchStateIdle uint8 = iota
	benchStateActive
	benchStateClosing
	benchStateGone
)

const microN = 4096

// ---- Microbenchmarks ----
//
// These isolate the per-operation cost of a single list primitive.
// They intentionally magnify wrapper and offset-arithmetic overhead.
// The connection pool benchmarks below are the representative comparison.

func BenchmarkMoveToFront(b *testing.B) {
	b.Run("pro", func(b *testing.B) {
		l := pro.NewList(func(c *benchConn) *pro.Hook { return &c.idleHook })
		nodes := make([]benchConn, microN)
		for i := range nodes {
			l.PushBack(&nodes[i])
		}
		target := &nodes[microN/2]

		b.ReportAllocs()
		for b.Loop() {
			l.MoveToFront(target)
			l.MoveToBack(target)
		}
	})

	b.Run("easy", func(b *testing.B) {
		d := easy.NewDeque(func(c *benchConn) *pro.Hook { return &c.idleHook })
		nodes := make([]benchConn, microN)
		for i := range nodes {
			d.PushBack(&nodes[i])
		}
		// easy.Deque has no MoveToFront; use UnsafeList for apples-to-apples.
		l := d.UnsafeList()
		target := &nodes[microN/2]

		b.ReportAllocs()
		for b.Loop() {
			l.MoveToFront(target)
			l.MoveToBack(target)
		}
	})

	b.Run("container_list", func(b *testing.B) {
		var l list.List
		elems := make([]*list.Element, microN)
		for i := range elems {
			elems[i] = l.PushBack(i)
		}
		target := elems[microN/2]

		b.ReportAllocs()
		for b.Loop() {
			l.MoveToFront(target)
			l.MoveToBack(target)
		}
	})

}

func BenchmarkRemoveMiddle(b *testing.B) {
	b.Run("pro", func(b *testing.B) {
		l := pro.NewList(func(c *benchConn) *pro.Hook { return &c.idleHook })
		nodes := make([]benchConn, microN)
		for i := range nodes {
			l.PushBack(&nodes[i])
		}
		target := &nodes[microN/2]

		b.ReportAllocs()
		for b.Loop() {
			l.Remove(target)
			l.PushBack(target)
		}
	})

	b.Run("easy", func(b *testing.B) {
		d := easy.NewDeque(func(c *benchConn) *pro.Hook { return &c.idleHook })
		nodes := make([]benchConn, microN)
		for i := range nodes {
			d.PushBack(&nodes[i])
		}
		target := &nodes[microN/2]

		b.ReportAllocs()
		for b.Loop() {
			d.Remove(target)
			d.PushBack(target)
		}
	})

	b.Run("container_list", func(b *testing.B) {
		var l list.List
		elems := make([]*list.Element, microN)
		for i := range elems {
			elems[i] = l.PushBack(i)
		}
		target := elems[microN/2]

		b.ReportAllocs()
		for b.Loop() {
			l.Remove(target)
			elems[microN/2] = l.PushBack(target.Value)
			target = elems[microN/2]
		}
	})

	b.Run("slice_scan", func(b *testing.B) {
		nodes := make([]benchConn, microN)
		s := make([]*benchConn, 0, microN+1)
		for i := range nodes {
			s = append(s, &nodes[i])
		}
		target := &nodes[microN/2]

		b.ReportAllocs()
		for b.Loop() {
			s = removeByScan(s, target)
			s = append(s, target)
		}
	})

}

func BenchmarkPushPop(b *testing.B) {
	b.Run("pro", func(b *testing.B) {
		l := pro.NewList(func(c *benchConn) *pro.Hook { return &c.idleHook })
		x := &benchConn{}
		l.PushBack(x)

		b.ReportAllocs()
		for b.Loop() {
			y := l.PopFront()
			l.PushBack(y)
		}
	})

	b.Run("easy_deque", func(b *testing.B) {
		d := easy.NewDeque(func(c *benchConn) *pro.Hook { return &c.idleHook })
		x := &benchConn{}
		d.PushBack(x)

		b.ReportAllocs()
		for b.Loop() {
			y := d.PopFront()
			d.PushBack(y)
		}
	})

	b.Run("easy_queue", func(b *testing.B) {
		q := easy.NewQueue(func(c *benchConn) *pro.Hook { return &c.idleHook })
		x := &benchConn{}
		q.Enqueue(x)

		b.ReportAllocs()
		for b.Loop() {
			y := q.Dequeue()
			q.Enqueue(y)
		}
	})

	b.Run("easy_sync_queue", func(b *testing.B) {
		q := easy.NewSyncQueue(func(c *benchConn) *pro.Hook { return &c.idleHook })
		x := &benchConn{}
		q.Enqueue(x)

		b.ReportAllocs()
		for b.Loop() {
			y := q.Dequeue()
			q.Enqueue(y)
		}
	})

}

// ---- Connection Pool Benchmark ----
//
// Models a connection pool with three operation classes:
//
//   Fast path (90%): acquire (idle→active) / release (active→idle).
//     Each transition touches TWO lists: the state list and a per-shard
//     index. This is the multi-list cost that real pools pay.
//
//   Eviction (8%): scan idle list from the cold end (front), inspect up to
//     maxScan candidates (container_of / type-assert), skip pinned, remove
//     stale ones from BOTH idle and shard lists. Up to maxEvict per pass.
//     Bounded scan mirrors real systems (clock sweep, sampled eviction).
//     This exercises iteration, conditional removal, and hook→owner cost.
//
//   Health check (2%): scan active list for stuck connections, move to
//     closing. Lower frequency, same iteration pattern.
//
// All four implementations use the same deterministic RNG seed and make
// identical decisions. The only variable is the data structure.

const (
	numShards = 16
	maxEvict  = 8
	maxScan   = 64
	pinnedPct = 10
)

func BenchmarkConnPool(b *testing.B) {
	for _, n := range []int{1000, 50_000} {
		b.Run("N="+strconv.Itoa(n), func(b *testing.B) {
			b.Run("pro", func(b *testing.B) {
				benchConnPoolPro(b, n)
			})
			b.Run("easy", func(b *testing.B) {
				benchConnPoolEasy(b, n)
			})
			b.Run("container_list", func(b *testing.B) {
				benchConnPoolContainerList(b, n)
			})
			b.Run("slice_scan", func(b *testing.B) {
				benchConnPoolSliceScan(b, n)
			})
		})
	}
}

func benchConnPoolPro(b *testing.B, n int) {
	const seed int64 = 0xC0FFEE12

	idle := pro.NewList(func(c *benchConn) *pro.Hook { return &c.idleHook })
	active := pro.NewList(func(c *benchConn) *pro.Hook { return &c.activeHook })
	closing := pro.NewList(func(c *benchConn) *pro.Hook { return &c.closingHook })
	shards := make([]*pro.List[benchConn], numShards)
	for i := range shards {
		shards[i] = pro.NewList(func(c *benchConn) *pro.Hook { return &c.shardHook })
	}

	conns := make([]benchConn, n)
	for i := range conns {
		conns[i].id = i
		conns[i].shard = uint8(i % numShards)
		conns[i].state = benchStateIdle
		conns[i].pinned = i%100 < pinnedPct
		idle.PushBack(&conns[i])
		shards[conns[i].shard].PushBack(&conns[i])
	}

	rng := rand.New(rand.NewSource(seed))
	var clock int64
	staleAge := int64(n)
	var mu sync.Mutex

	b.ReportAllocs()
	for b.Loop() {
		clock++
		op := rng.Intn(100)
		mu.Lock()
		switch {
		case op < 90:
			c := &conns[rng.Intn(n)]
			switch c.state {
			case benchStateIdle:
				idle.Remove(c)
				shards[c.shard].Remove(c)
				active.PushBack(c)
				c.lastUsed = clock
				c.state = benchStateActive
			case benchStateActive:
				active.Remove(c)
				idle.PushBack(c)
				shards[c.shard].PushBack(c)
				c.state = benchStateIdle
			case benchStateClosing:
				closing.Remove(c)
				c.state = benchStateGone
			case benchStateGone:
				idle.PushBack(c)
				shards[c.shard].PushBack(c)
				c.state = benchStateIdle
			}
		case op < 98:
			scanned, evicted := 0, 0
			cur := idle.Cursor()
			for cur.Next() && evicted < maxEvict && scanned < maxScan {
				scanned++
				c := cur.Value()
				if c.pinned || c.lastUsed >= clock-staleAge {
					continue
				}
				cur.Remove()
				shards[c.shard].Remove(c)
				closing.PushBack(c)
				c.state = benchStateClosing
				evicted++
			}
		default:
			scanned, evicted := 0, 0
			cur := active.Cursor()
			stuckAge := staleAge * 2
			for cur.Next() && evicted < maxEvict && scanned < maxScan {
				scanned++
				c := cur.Value()
				if c.lastUsed >= clock-stuckAge {
					continue
				}
				cur.Remove()
				closing.PushBack(c)
				c.state = benchStateClosing
				evicted++
			}
		}
		mu.Unlock()
	}
}

func benchConnPoolEasy(b *testing.B, n int) {
	const seed int64 = 0xC0FFEE12

	idleSpec := easy.NewSpec(func(c *benchConn) *pro.Hook { return &c.idleHook })
	activeSpec := easy.NewSpec(func(c *benchConn) *pro.Hook { return &c.activeHook })
	closingSpec := easy.NewSpec(func(c *benchConn) *pro.Hook { return &c.closingHook })
	shardSpec := easy.NewSpec(func(c *benchConn) *pro.Hook { return &c.shardHook })

	idle := idleSpec.Deque()
	active := activeSpec.Deque()
	closing := closingSpec.Deque()
	shards := make([]*easy.Deque[benchConn], numShards)
	for i := range shards {
		shards[i] = shardSpec.Deque()
	}

	conns := make([]benchConn, n)
	for i := range conns {
		conns[i].id = i
		conns[i].shard = uint8(i % numShards)
		conns[i].state = benchStateIdle
		conns[i].pinned = i%100 < pinnedPct
		idle.PushBack(&conns[i])
		shards[conns[i].shard].PushBack(&conns[i])
	}

	rng := rand.New(rand.NewSource(seed))
	var clock int64
	staleAge := int64(n)
	var mu sync.Mutex

	b.ReportAllocs()
	for b.Loop() {
		clock++
		op := rng.Intn(100)
		mu.Lock()
		switch {
		case op < 90:
			c := &conns[rng.Intn(n)]
			switch c.state {
			case benchStateIdle:
				idle.Remove(c)
				shards[c.shard].Remove(c)
				active.PushBack(c)
				c.lastUsed = clock
				c.state = benchStateActive
			case benchStateActive:
				active.Remove(c)
				idle.PushBack(c)
				shards[c.shard].PushBack(c)
				c.state = benchStateIdle
			case benchStateClosing:
				closing.Remove(c)
				c.state = benchStateGone
			case benchStateGone:
				idle.PushBack(c)
				shards[c.shard].PushBack(c)
				c.state = benchStateIdle
			}
		case op < 98:
			scanned, evicted := 0, 0
			cur := idle.UnsafeList().Cursor()
			for cur.Next() && evicted < maxEvict && scanned < maxScan {
				scanned++
				c := cur.Value()
				if c.pinned || c.lastUsed >= clock-staleAge {
					continue
				}
				cur.Remove()
				shards[c.shard].Remove(c)
				closing.PushBack(c)
				c.state = benchStateClosing
				evicted++
			}
		default:
			scanned, evicted := 0, 0
			stuckAge := staleAge * 2
			cur := active.UnsafeList().Cursor()
			for cur.Next() && evicted < maxEvict && scanned < maxScan {
				scanned++
				c := cur.Value()
				if c.lastUsed >= clock-stuckAge {
					continue
				}
				cur.Remove()
				closing.PushBack(c)
				c.state = benchStateClosing
				evicted++
			}
		}
		mu.Unlock()
	}
}

func benchConnPoolContainerList(b *testing.B, n int) {
	const seed int64 = 0xC0FFEE12

	var idle, active, closing list.List
	shardLists := make([]list.List, numShards)

	conns := make([]benchConn, n)
	for i := range conns {
		conns[i].id = i
		conns[i].shard = uint8(i % numShards)
		conns[i].state = benchStateIdle
		conns[i].pinned = i%100 < pinnedPct
		conns[i].idleElem = idle.PushBack(&conns[i])
		conns[i].shardElem = shardLists[conns[i].shard].PushBack(&conns[i])
	}

	rng := rand.New(rand.NewSource(seed))
	var clock int64
	staleAge := int64(n)
	var mu sync.Mutex

	b.ReportAllocs()
	for b.Loop() {
		clock++
		op := rng.Intn(100)
		mu.Lock()
		switch {
		case op < 90:
			c := &conns[rng.Intn(n)]
			switch c.state {
			case benchStateIdle:
				idle.Remove(c.idleElem)
				c.idleElem = nil
				shardLists[c.shard].Remove(c.shardElem)
				c.shardElem = nil
				c.activeElem = active.PushBack(c)
				c.lastUsed = clock
				c.state = benchStateActive
			case benchStateActive:
				active.Remove(c.activeElem)
				c.activeElem = nil
				c.idleElem = idle.PushBack(c)
				c.shardElem = shardLists[c.shard].PushBack(c)
				c.state = benchStateIdle
			case benchStateClosing:
				closing.Remove(c.closingElem)
				c.closingElem = nil
				c.state = benchStateGone
			case benchStateGone:
				c.idleElem = idle.PushBack(c)
				c.shardElem = shardLists[c.shard].PushBack(c)
				c.state = benchStateIdle
			}
		case op < 98:
			scanned, evicted := 0, 0
			for e := idle.Front(); e != nil && evicted < maxEvict && scanned < maxScan; {
				scanned++
				next := e.Next()
				c := e.Value.(*benchConn)
				if c.pinned || c.lastUsed >= clock-staleAge {
					e = next
					continue
				}
				idle.Remove(e)
				c.idleElem = nil
				shardLists[c.shard].Remove(c.shardElem)
				c.shardElem = nil
				c.closingElem = closing.PushBack(c)
				c.state = benchStateClosing
				evicted++
				e = next
			}
		default:
			scanned, evicted := 0, 0
			stuckAge := staleAge * 2
			for e := active.Front(); e != nil && evicted < maxEvict && scanned < maxScan; {
				scanned++
				next := e.Next()
				c := e.Value.(*benchConn)
				if c.lastUsed >= clock-stuckAge {
					e = next
					continue
				}
				active.Remove(e)
				c.activeElem = nil
				c.closingElem = closing.PushBack(c)
				c.state = benchStateClosing
				evicted++
				e = next
			}
		}
		mu.Unlock()
	}
}

func benchConnPoolSliceScan(b *testing.B, n int) {
	const seed int64 = 0xC0FFEE12

	conns := make([]benchConn, n)
	idle := make([]*benchConn, 0, n)
	active := make([]*benchConn, 0, n)
	closing := make([]*benchConn, 0, n)
	shardSlices := make([][]*benchConn, numShards)
	for i := range shardSlices {
		shardSlices[i] = make([]*benchConn, 0, n/numShards+1)
	}

	for i := range conns {
		conns[i].id = i
		conns[i].shard = uint8(i % numShards)
		conns[i].state = benchStateIdle
		conns[i].pinned = i%100 < pinnedPct
		idle = append(idle, &conns[i])
		shardSlices[conns[i].shard] = append(shardSlices[conns[i].shard], &conns[i])
	}

	rng := rand.New(rand.NewSource(seed))
	var clock int64
	staleAge := int64(n)
	var mu sync.Mutex

	b.ReportAllocs()
	for b.Loop() {
		clock++
		op := rng.Intn(100)
		mu.Lock()
		switch {
		case op < 90:
			c := &conns[rng.Intn(n)]
			switch c.state {
			case benchStateIdle:
				idle = removeByScan(idle, c)
				shardSlices[c.shard] = removeByScan(shardSlices[c.shard], c)
				active = append(active, c)
				c.lastUsed = clock
				c.state = benchStateActive
			case benchStateActive:
				active = removeByScan(active, c)
				idle = append(idle, c)
				shardSlices[c.shard] = append(shardSlices[c.shard], c)
				c.state = benchStateIdle
			case benchStateClosing:
				closing = removeByScan(closing, c)
				c.state = benchStateGone
			case benchStateGone:
				idle = append(idle, c)
				shardSlices[c.shard] = append(shardSlices[c.shard], c)
				c.state = benchStateIdle
			}
		case op < 98:
			scanned, evicted := 0, 0
			j := 0
			for j < len(idle) && evicted < maxEvict && scanned < maxScan {
				scanned++
				c := idle[j]
				if c.pinned || c.lastUsed >= clock-staleAge {
					j++
					continue
				}
				copy(idle[j:], idle[j+1:])
				idle[len(idle)-1] = nil
				idle = idle[:len(idle)-1]
				shardSlices[c.shard] = removeByScan(shardSlices[c.shard], c)
				closing = append(closing, c)
				c.state = benchStateClosing
				evicted++
			}
		default:
			scanned, evicted := 0, 0
			stuckAge := staleAge * 2
			j := 0
			for j < len(active) && evicted < maxEvict && scanned < maxScan {
				scanned++
				c := active[j]
				if c.lastUsed >= clock-stuckAge {
					j++
					continue
				}
				copy(active[j:], active[j+1:])
				active[len(active)-1] = nil
				active = active[:len(active)-1]
				closing = append(closing, c)
				c.state = benchStateClosing
				evicted++
			}
		}
		mu.Unlock()
	}
}

func removeByScan(s []*benchConn, target *benchConn) []*benchConn {
	for i := range s {
		if s[i] == target {
			copy(s[i:], s[i+1:])
			s[len(s)-1] = nil
			return s[:len(s)-1]
		}
	}
	panic("target not found")
}
