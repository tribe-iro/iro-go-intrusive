package pro

import (
	"slices"
	"testing"
)

func TestClear(t *testing.T) {
	l := NewList(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}}
	for i := range items {
		l.PushBack(&items[i])
	}

	l.Clear()
	if got := l.Len(); got != 0 {
		t.Fatalf("Len()=%d want 0", got)
	}
	if l.Front() != nil || l.Back() != nil {
		t.Fatalf("expected nil Front/Back after Clear")
	}
	for i := range items {
		if l.IsLinked(&items[i]) {
			t.Fatalf("item %d should be unlinked after Clear", i)
		}
	}
	checkInvariants(t, l)
}

func TestRemoveIf(t *testing.T) {
	l := NewList(testItemHook)
	items := []testItem{{id: 1}, {id: 2}, {id: 3}, {id: 4}, {id: 5}, {id: 6}}
	for i := range items {
		l.PushBack(&items[i])
	}

	removed := l.RemoveIf(func(x *testItem) bool { return x.id%2 == 0 })
	if removed != 3 {
		t.Fatalf("RemoveIf removed=%d want 3", removed)
	}
	if got := orderOf(l); !slices.Equal(got, []int{1, 3, 5}) {
		t.Fatalf("order after RemoveIf=%v want [1 3 5]", got)
	}
	checkInvariants(t, l)
}

func TestRemoveIfNilPredicatePanics(t *testing.T) {
	l := NewList(testItemHook)
	mustPanicContains(t, func() { l.RemoveIf(nil) }, "pro: nil predicate")
}
