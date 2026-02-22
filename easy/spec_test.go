package easy

import "testing"

func TestSpecDequeAndQueueSmoke(t *testing.T) {
	s := NewSpec(testItemHook)

	d := s.Deque()
	dItems := []testItem{{id: 1}, {id: 2}, {id: 3}}
	d.PushBack(&dItems[0])
	d.PushBack(&dItems[1])
	d.PushFront(&dItems[2])

	if got := d.Len(); got != 3 {
		t.Fatalf("deque Len()=%d want 3", got)
	}
	if got := d.PopFront(); got != &dItems[2] {
		t.Fatalf("deque PopFront()=%p want %p", got, &dItems[2])
	}
	if got := d.PopBack(); got != &dItems[1] {
		t.Fatalf("deque PopBack()=%p want %p", got, &dItems[1])
	}
	if got := d.PopFront(); got != &dItems[0] {
		t.Fatalf("deque PopFront()=%p want %p", got, &dItems[0])
	}
	if !d.Empty() {
		t.Fatalf("expected deque empty")
	}

	q := s.Queue()
	qItems := []testItem{{id: 10}, {id: 11}}
	q.Enqueue(&qItems[0])
	q.Enqueue(&qItems[1])
	if got := q.Peek(); got != &qItems[0] {
		t.Fatalf("queue Peek()=%p want %p", got, &qItems[0])
	}
	if got := q.Dequeue(); got != &qItems[0] {
		t.Fatalf("queue Dequeue()=%p want %p", got, &qItems[0])
	}
	if got := q.Dequeue(); got != &qItems[1] {
		t.Fatalf("queue Dequeue()=%p want %p", got, &qItems[1])
	}
	if !q.Empty() {
		t.Fatalf("expected queue empty")
	}
}

func TestSpecBuildsIndependentLists(t *testing.T) {
	s := NewSpec(testItemHook)
	a := s.Deque()
	b := s.Deque()

	x := &testItem{id: 1}
	y := &testItem{id: 2}

	a.PushBack(x)
	b.PushBack(y)

	if got := a.Len(); got != 1 {
		t.Fatalf("a.Len()=%d want 1", got)
	}
	if got := b.Len(); got != 1 {
		t.Fatalf("b.Len()=%d want 1", got)
	}
	if got := a.PopFront(); got != x {
		t.Fatalf("a.PopFront()=%p want %p", got, x)
	}
	if got := b.PopFront(); got != y {
		t.Fatalf("b.PopFront()=%p want %p", got, y)
	}
}

func TestZeroValuePanics(t *testing.T) {
	var s Spec[testItem]
	mustPanicContains(t, func() { _ = s.Offset() }, "easy: uninitialized spec")

	var d Deque[testItem]
	mustPanicContains(t, func() { _ = d.Len() }, "easy: uninitialized deque")

	var q Queue[testItem]
	mustPanicContains(t, func() { _ = q.Len() }, "easy: uninitialized queue")

	var sd SyncDeque[testItem]
	mustPanicContains(t, func() { _ = sd.Len() }, "easy: uninitialized sync deque")

	var sq SyncQueue[testItem]
	mustPanicContains(t, func() { _ = sq.Len() }, "easy: uninitialized sync queue")
}
