package easy

import (
	"slices"
	"testing"
)

func TestQueueRemoveByPointer(t *testing.T) {
	q := NewQueue(testItemHook)
	items := []testItem{{id: 10}, {id: 11}, {id: 12}}
	for i := range items {
		q.Enqueue(&items[i])
	}

	q.Remove(&items[1])
	if got := q.Len(); got != 2 {
		t.Fatalf("Len()=%d want 2", got)
	}
	if got := q.Dequeue(); got != &items[0] {
		t.Fatalf("Dequeue()=%p want %p", got, &items[0])
	}
	if got := q.Dequeue(); got != &items[2] {
		t.Fatalf("Dequeue()=%p want %p", got, &items[2])
	}
}

func TestQueueIsLinked(t *testing.T) {
	q := NewQueue(testItemHook)
	x := &testItem{id: 1}

	if q.IsLinked(x) {
		t.Fatalf("expected unlinked before enqueue")
	}

	q.Enqueue(x)
	if !q.IsLinked(x) {
		t.Fatalf("expected linked after enqueue")
	}

	q.Dequeue()
	if q.IsLinked(x) {
		t.Fatalf("expected unlinked after dequeue")
	}
}

func TestQueueDrain(t *testing.T) {
	q := NewQueue(testItemHook)
	items := []testItem{{id: 10}, {id: 11}, {id: 12}}
	for i := range items {
		q.Enqueue(&items[i])
	}

	got := make([]int, 0, len(items))
	for x := range q.Drain() {
		got = append(got, x.id)
	}
	if want := []int{10, 11, 12}; !slices.Equal(got, want) {
		t.Fatalf("drain=%v want %v", got, want)
	}
	if !q.Empty() {
		t.Fatalf("expected empty after full drain")
	}
}
