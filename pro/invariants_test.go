package pro

import (
	"testing"

	"iro-go-intrusive/internal/rawlist"
)

type testItem struct {
	id   int
	hook Hook
}

func testItemHook(x *testItem) *Hook {
	return &x.hook
}

func checkInvariants[T any](t *testing.T, l *List[T]) {
	t.Helper()

	s := l.raw.Sentinel()
	if s == nil {
		t.Fatalf("nil sentinel")
	}

	next := rawlist.NextLink(s)
	prev := rawlist.PrevLink(s)
	if next == nil || prev == nil {
		t.Fatalf("sentinel has nil link: next=%p prev=%p", next, prev)
	}

	if l.Len() == 0 {
		if next != s || prev != s {
			t.Fatalf("empty invariant failed: next=%p prev=%p sentinel=%p", next, prev, s)
		}
		return
	}

	if rawlist.PrevLink(next) != s {
		t.Fatalf("non-empty invariant failed: s.next.prev=%p sentinel=%p", rawlist.PrevLink(next), s)
	}
	if rawlist.NextLink(prev) != s {
		t.Fatalf("non-empty invariant failed: s.prev.next=%p sentinel=%p", rawlist.NextLink(prev), s)
	}

	count := 0
	limit := l.Len() + 1
	cur := next
	for steps := 0; ; steps++ {
		if steps > limit {
			t.Fatalf("forward traversal exceeded limit (len=%d), likely cycle without sentinel", l.Len())
		}
		if cur == s {
			break
		}

		n := rawlist.NextLink(cur)
		p := rawlist.PrevLink(cur)
		if n == nil || p == nil {
			t.Fatalf("node has nil links: node=%p next=%p prev=%p", cur, n, p)
		}
		if rawlist.PrevLink(n) != cur {
			t.Fatalf("link invariant failed: node.next.prev=%p node=%p", rawlist.PrevLink(n), cur)
		}
		if rawlist.NextLink(p) != cur {
			t.Fatalf("link invariant failed: node.prev.next=%p node=%p", rawlist.NextLink(p), cur)
		}

		count++
		cur = n
	}

	if count != l.Len() {
		t.Fatalf("length mismatch: traversal=%d Len()=%d", count, l.Len())
	}
}

func orderOf(l *List[testItem]) []int {
	out := make([]int, 0, l.Len())
	it := l.Iter()
	for it.Next() {
		out = append(out, it.Value().id)
	}
	return out
}

func TestInsertBeforeEdgeCases(t *testing.T) {
	l := NewList(testItemHook)
	items := make([]testItem, 6)
	for i := range items {
		items[i].id = i + 1
	}

	// insert before front (length 1)
	l.PushBack(&items[0])
	l.InsertBefore(&items[0], &items[1])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 2 || got[0] != 2 || got[1] != 1 {
		t.Fatalf("insert before front (len=1): %v", got)
	}

	// insert before front (length 2)
	l.InsertBefore(&items[1], &items[2])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 3 || got[0] != 3 || got[1] != 2 || got[2] != 1 {
		t.Fatalf("insert before front (len=2): %v", got)
	}

	// insert before middle
	l.InsertBefore(&items[1], &items[3])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 4 || got[0] != 3 || got[1] != 4 || got[2] != 2 || got[3] != 1 {
		t.Fatalf("insert before middle: %v", got)
	}

	// insert before back
	l.InsertBefore(&items[0], &items[4])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 5 || got[4] != 1 || got[3] != 5 {
		t.Fatalf("insert before back: %v", got)
	}
}

func TestInsertAfterEdgeCases(t *testing.T) {
	l := NewList(testItemHook)
	items := make([]testItem, 6)
	for i := range items {
		items[i].id = i + 1
	}

	// insert after back (length 1)
	l.PushBack(&items[0])
	l.InsertAfter(&items[0], &items[1])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("insert after back (len=1): %v", got)
	}

	// insert after back (length 2)
	l.InsertAfter(&items[1], &items[2])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("insert after back (len=2): %v", got)
	}

	// insert after front
	l.InsertAfter(&items[0], &items[3])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 4 || got[0] != 1 || got[1] != 4 || got[2] != 2 || got[3] != 3 {
		t.Fatalf("insert after front: %v", got)
	}

	// insert after middle
	l.InsertAfter(&items[3], &items[4])
	checkInvariants(t, l)
	if got := orderOf(l); len(got) != 5 || got[1] != 4 || got[2] != 5 {
		t.Fatalf("insert after middle: %v", got)
	}
}

func TestInvariantCheckerSmoke(t *testing.T) {
	l := NewList(testItemHook)
	items := make([]testItem, 4)
	for i := range items {
		items[i].id = i + 1
	}

	checkInvariants(t, l)

	l.PushBack(&items[0])
	checkInvariants(t, l)

	l.PushFront(&items[1])
	checkInvariants(t, l)

	l.InsertAfter(&items[0], &items[2])
	checkInvariants(t, l)

	l.MoveToFront(&items[2])
	checkInvariants(t, l)

	l.Remove(&items[1])
	checkInvariants(t, l)

	if got := orderOf(l); len(got) != 2 || got[0] != 3 || got[1] != 1 {
		t.Fatalf("unexpected order after smoke sequence: %v", got)
	}
}
