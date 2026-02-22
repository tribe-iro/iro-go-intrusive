package easy

import (
	"slices"
	"sync"
	"testing"
)

func TestSyncDequePanicUnlockAndWithLock(t *testing.T) {
	d := NewSyncDeque(testItemHook)

	mustPanicContains(t, func() { d.PushBack(nil) }, "pro: nil item")
	x := &testItem{id: 1}
	d.PushBack(x)
	if got := d.PopFront(); got != x {
		t.Fatalf("PopFront()=%p want %p", got, x)
	}

	mustPanicContains(t, func() { d.WithLock(nil) }, "easy: nil WithLock callback")

	items := []testItem{{id: 8}, {id: 9}}
	d.WithLock(func(locked *Deque[testItem]) {
		locked.PushBack(&items[0])
		locked.PushBack(&items[1])
		if got := locked.Len(); got != 2 {
			t.Fatalf("locked.Len()=%d want 2", got)
		}
	})
	if got := d.Len(); got != 2 {
		t.Fatalf("Len()=%d want 2", got)
	}
}

func TestSyncQueueConcurrentPattern(t *testing.T) {
	q := NewSyncQueue(testItemHook)
	const n = 256
	items := make([]testItem, n)
	for i := range items {
		items[i].id = i
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range items {
			q.Enqueue(&items[i])
		}
	})
	wg.Go(func() {
		for range items {
			for {
				if q.Dequeue() != nil {
					break
				}
			}
		}
	})
	wg.Wait()

	if got := q.Len(); got != 0 {
		t.Fatalf("Len()=%d want 0", got)
	}
}

func TestSyncRemoveIfLocked(t *testing.T) {
	d := NewSyncDeque(testItemHook)
	dItems := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}}
	for i := range dItems {
		d.PushBack(&dItems[i])
	}
	if removed := d.RemoveIfLocked(func(x *testItem) bool { return x.id%2 == 0 }); removed != 2 {
		t.Fatalf("SyncDeque RemoveIfLocked removed=%d want 2", removed)
	}
	if got := d.Len(); got != 2 {
		t.Fatalf("SyncDeque Len()=%d want 2", got)
	}

	q := NewSyncQueue(testItemHook)
	qItems := []testItem{{id: 10}, {id: 11}, {id: 12}, {id: 13}}
	for i := range qItems {
		q.Enqueue(&qItems[i])
	}
	if removed := q.RemoveIfLocked(func(x *testItem) bool { return x.id >= 12 }); removed != 2 {
		t.Fatalf("SyncQueue RemoveIfLocked removed=%d want 2", removed)
	}
	if got := q.Len(); got != 2 {
		t.Fatalf("SyncQueue Len()=%d want 2", got)
	}
}

func TestSyncDequeRemoveByPointer(t *testing.T) {
	d := NewSyncDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}}
	for i := range items {
		d.PushBack(&items[i])
	}

	d.Remove(&items[1])
	if got := d.Len(); got != 2 {
		t.Fatalf("Len()=%d want 2", got)
	}
}

func TestSyncQueueRemoveByPointer(t *testing.T) {
	q := NewSyncQueue(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}}
	for i := range items {
		q.Enqueue(&items[i])
	}

	q.Remove(&items[1])
	if got := q.Len(); got != 2 {
		t.Fatalf("Len()=%d want 2", got)
	}
}

func TestSyncDequeIsLinked(t *testing.T) {
	d := NewSyncDeque(testItemHook)
	x := &testItem{id: 1}

	if d.IsLinked(x) {
		t.Fatalf("expected unlinked")
	}
	d.PushBack(x)
	if !d.IsLinked(x) {
		t.Fatalf("expected linked")
	}
	d.Remove(x)
	if d.IsLinked(x) {
		t.Fatalf("expected unlinked after remove")
	}
}

func TestSyncQueueIsLinked(t *testing.T) {
	q := NewSyncQueue(testItemHook)
	x := &testItem{id: 1}

	if q.IsLinked(x) {
		t.Fatalf("expected unlinked")
	}
	q.Enqueue(x)
	if !q.IsLinked(x) {
		t.Fatalf("expected linked")
	}
	q.Remove(x)
	if q.IsLinked(x) {
		t.Fatalf("expected unlinked after remove")
	}
}

func TestSyncDequeDrainAll(t *testing.T) {
	d := NewSyncDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}}
	for i := range items {
		d.PushBack(&items[i])
	}

	got := make([]int, 0, len(items))
	d.DrainAll(func(x *testItem) {
		got = append(got, x.id)
	})
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Fatalf("drain=%v want %v", got, want)
	}
	if !d.Empty() {
		t.Fatalf("expected empty after DrainAll")
	}
}

func TestSyncQueueDrainAll(t *testing.T) {
	q := NewSyncQueue(testItemHook)
	items := []testItem{{id: 10}, {id: 11}, {id: 12}}
	for i := range items {
		q.Enqueue(&items[i])
	}

	got := make([]int, 0, len(items))
	q.DrainAll(func(x *testItem) {
		got = append(got, x.id)
	})
	if want := []int{10, 11, 12}; !slices.Equal(got, want) {
		t.Fatalf("drain=%v want %v", got, want)
	}
	if !q.Empty() {
		t.Fatalf("expected empty after DrainAll")
	}
}

func TestDrainAllNilCallbackPanics(t *testing.T) {
	d := NewSyncDeque(testItemHook)
	mustPanicContains(t, func() { d.DrainAll(nil) }, "easy: nil Drain callback")

	q := NewSyncQueue(testItemHook)
	mustPanicContains(t, func() { q.DrainAll(nil) }, "easy: nil Drain callback")
}

func TestDrainAllPanicReleasesLock(t *testing.T) {
	d := NewSyncDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}}
	for i := range items {
		d.PushBack(&items[i])
	}

	// panic on second element
	mustPanicContains(t, func() {
		d.DrainAll(func(x *testItem) {
			if x.id == 2 {
				panic("boom")
			}
		})
	}, "boom")

	// mutex must have been released by defer — verify by calling a method
	// first element was already popped, second was popped before panic, third remains
	if got := d.Len(); got != 1 {
		t.Fatalf("SyncDeque Len()=%d want 1", got)
	}
	// push should succeed (mutex not stuck)
	extra := &testItem{id: 99}
	d.PushBack(extra)
	if got := d.Len(); got != 2 {
		t.Fatalf("SyncDeque Len()=%d want 2 after push", got)
	}

	q := NewSyncQueue(testItemHook)
	qItems := []testItem{{id: 10}, {id: 11}, {id: 12}}
	for i := range qItems {
		q.Enqueue(&qItems[i])
	}

	mustPanicContains(t, func() {
		q.DrainAll(func(x *testItem) {
			if x.id == 11 {
				panic("boom")
			}
		})
	}, "boom")

	if got := q.Len(); got != 1 {
		t.Fatalf("SyncQueue Len()=%d want 1", got)
	}
	extra2 := &testItem{id: 99}
	q.Enqueue(extra2)
	if got := q.Len(); got != 2 {
		t.Fatalf("SyncQueue Len()=%d want 2 after enqueue", got)
	}
}

func TestWithLockPanicReleasesLock(t *testing.T) {
	d := NewSyncDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}}
	for i := range items {
		d.PushBack(&items[i])
	}

	mustPanicContains(t, func() {
		d.WithLock(func(locked *Deque[testItem]) {
			panic("boom")
		})
	}, "boom")

	// mutex must have been released — verify by calling methods
	if got := d.Len(); got != 2 {
		t.Fatalf("SyncDeque Len()=%d want 2", got)
	}
	extra := &testItem{id: 99}
	d.PushBack(extra)
	if got := d.Len(); got != 3 {
		t.Fatalf("SyncDeque Len()=%d want 3 after push", got)
	}

	q := NewSyncQueue(testItemHook)
	qItems := []testItem{{id: 10}, {id: 11}}
	for i := range qItems {
		q.Enqueue(&qItems[i])
	}

	mustPanicContains(t, func() {
		q.WithLock(func(locked *Queue[testItem]) {
			panic("boom")
		})
	}, "boom")

	if got := q.Len(); got != 2 {
		t.Fatalf("SyncQueue Len()=%d want 2", got)
	}
	extra2 := &testItem{id: 99}
	q.Enqueue(extra2)
	if got := q.Len(); got != 3 {
		t.Fatalf("SyncQueue Len()=%d want 3 after enqueue", got)
	}
}
