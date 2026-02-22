package easy

import (
	"slices"
	"testing"
)

func TestDequeRemoveIfAndIterOrder(t *testing.T) {
	d := NewDeque(testItemHook)
	items := make([]testItem, 8)
	for i := range items {
		items[i].id = i
		d.PushBack(&items[i])
	}

	if removed := d.RemoveIf(func(x *testItem) bool { return x.id%2 == 0 }); removed != 4 {
		t.Fatalf("RemoveIf removed=%d want 4", removed)
	}

	forward := make([]int, 0, d.Len())
	for x := range d.All() {
		forward = append(forward, x.id)
	}
	if want := []int{1, 3, 5, 7}; !slices.Equal(forward, want) {
		t.Fatalf("forward=%v want %v", forward, want)
	}

	backward := make([]int, 0, d.Len())
	for x := range d.Backward() {
		backward = append(backward, x.id)
	}
	if want := []int{7, 5, 3, 1}; !slices.Equal(backward, want) {
		t.Fatalf("backward=%v want %v", backward, want)
	}
}

func TestDequeRemoveByPointer(t *testing.T) {
	d := NewDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}}
	for i := range items {
		d.PushBack(&items[i])
	}

	// remove middle
	d.Remove(&items[1])
	if got := d.Len(); got != 3 {
		t.Fatalf("Len()=%d want 3", got)
	}

	// remove front
	d.Remove(&items[0])
	if got := d.Front(); got != &items[2] {
		t.Fatalf("Front()=%p want %p", got, &items[2])
	}

	// remove back
	d.Remove(&items[3])
	if got := d.Len(); got != 1 {
		t.Fatalf("Len()=%d want 1", got)
	}
	if got := d.Front(); got != &items[2] {
		t.Fatalf("last item=%p want %p", got, &items[2])
	}
}

func TestDequeInsertBeforeAfter(t *testing.T) {
	d := NewDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}, {id: 5}}

	d.PushBack(&items[0]) // [1]
	d.PushBack(&items[2]) // [1, 3]

	// insert before: [1, 2, 3]
	d.InsertBefore(&items[2], &items[1])

	// insert after: [1, 2, 3, 4]
	d.InsertAfter(&items[2], &items[3])

	// insert before front: [5, 1, 2, 3, 4]
	d.InsertBefore(&items[0], &items[4])

	got := make([]int, 0, d.Len())
	for x := range d.All() {
		got = append(got, x.id)
	}
	if want := []int{5, 1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Fatalf("order=%v want %v", got, want)
	}
}

func TestDequeIsLinked(t *testing.T) {
	d := NewDeque(testItemHook)
	x := &testItem{id: 1}

	if d.IsLinked(x) {
		t.Fatalf("expected unlinked before insert")
	}

	d.PushBack(x)
	if !d.IsLinked(x) {
		t.Fatalf("expected linked after insert")
	}

	d.Remove(x)
	if d.IsLinked(x) {
		t.Fatalf("expected unlinked after remove")
	}

	// nil returns false
	if d.IsLinked(nil) {
		t.Fatalf("expected nil to be unlinked")
	}
}

func TestDequeDrain(t *testing.T) {
	d := NewDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}}
	for i := range items {
		d.PushBack(&items[i])
	}

	got := make([]int, 0, len(items))
	for x := range d.Drain() {
		got = append(got, x.id)
	}
	if want := []int{1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Fatalf("drain=%v want %v", got, want)
	}
	if !d.Empty() {
		t.Fatalf("expected empty after full drain")
	}
}

func TestDequeDrainEarlyBreak(t *testing.T) {
	d := NewDeque(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}}
	for i := range items {
		d.PushBack(&items[i])
	}

	count := 0
	for range d.Drain() {
		count++
		if count == 2 {
			break
		}
	}
	if got := d.Len(); got != 2 {
		t.Fatalf("Len()=%d want 2 after partial drain", got)
	}
}

func TestNilPredicatePanics(t *testing.T) {
	d := NewDeque(testItemHook)
	mustPanicContains(t, func() { d.RemoveIf(nil) }, "easy: nil predicate")
}
