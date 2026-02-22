package pro

import (
	"slices"
	"testing"
)

func TestAllAndBackwardOrder(t *testing.T) {
	l := NewList(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}, {id: 5}}
	for i := range items {
		l.PushBack(&items[i])
	}

	var forward []int
	for x := range l.All() {
		forward = append(forward, x.id)
	}
	if want := []int{1, 2, 3, 4, 5}; !slices.Equal(forward, want) {
		t.Fatalf("All order=%v want %v", forward, want)
	}

	var backward []int
	for x := range l.Backward() {
		backward = append(backward, x.id)
	}
	if want := []int{5, 4, 3, 2, 1}; !slices.Equal(backward, want) {
		t.Fatalf("Backward order=%v want %v", backward, want)
	}
}

func TestAllEarlyStop(t *testing.T) {
	l := NewList(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}}
	for i := range items {
		l.PushBack(&items[i])
	}

	var got []int
	for x := range l.All() {
		got = append(got, x.id)
		if len(got) == 2 {
			break
		}
	}
	if want := []int{1, 2}; !slices.Equal(got, want) {
		t.Fatalf("prefix from All=%v want %v", got, want)
	}
}

func TestIteratorValueLifecycle(t *testing.T) {
	l := NewList(testItemHook)
	a := &testItem{id: 1}
	b := &testItem{id: 2}
	l.PushBack(a)
	l.PushBack(b)

	it := l.Iter()
	if got := it.Value(); got != nil {
		t.Fatalf("Value before first Next=%p want nil", got)
	}
	if !it.Next() {
		t.Fatalf("first Next()=false want true")
	}
	if got := it.Value(); got != a {
		t.Fatalf("first Value=%p want %p", got, a)
	}
	if !it.Next() {
		t.Fatalf("second Next()=false want true")
	}
	if got := it.Value(); got != b {
		t.Fatalf("second Value=%p want %p", got, b)
	}
	if it.Next() {
		t.Fatalf("third Next()=true want false")
	}
	if got := it.Value(); got != nil {
		t.Fatalf("Value after exhaustion=%p want nil", got)
	}
}

func TestCursorRemoveCurrentKeepsTraversalStable(t *testing.T) {
	l := NewList(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}, {id: 5}}
	for i := range items {
		l.PushBack(&items[i])
	}

	c := l.Cursor()
	var visited []int
	for c.Next() {
		x := c.Value()
		visited = append(visited, x.id)
		if x.id%2 == 0 {
			c.Remove()
		}
	}
	if want := []int{1, 2, 3, 4, 5}; !slices.Equal(visited, want) {
		t.Fatalf("visited=%v want %v", visited, want)
	}
	if got := orderOf(l); !slices.Equal(got, []int{1, 3, 5}) {
		t.Fatalf("post-remove order=%v want [1 3 5]", got)
	}
	checkInvariants(t, l)
}

func TestCursorRemoveWithoutCurrentPanics(t *testing.T) {
	l := NewList(testItemHook)
	c := l.Cursor()
	mustPanicContains(t, func() { c.Remove() }, "pro: cursor remove without current element")

	x := &testItem{id: 1}
	l.PushBack(x)
	c = l.Cursor()
	if !c.Next() {
		t.Fatalf("expected cursor current")
	}
	c.Remove()
	mustPanicContains(t, func() { c.Remove() }, "pro: cursor remove without current element")
}
