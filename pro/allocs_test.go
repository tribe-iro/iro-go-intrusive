package pro

import "testing"

func TestAllocsCoreOps(t *testing.T) {
	t.Run("PushBackRemove", func(t *testing.T) {
		l := NewList(testItemHook)
		x := &testItem{id: 1}
		allocs := testing.AllocsPerRun(1_000, func() {
			l.PushBack(x)
			l.Remove(x)
		})
		if allocs != 0 {
			t.Fatalf("PushBack+Remove allocs/op=%.2f want 0", allocs)
		}
	})

	t.Run("MoveToFront", func(t *testing.T) {
		l := NewList(testItemHook)
		a := &testItem{id: 1}
		b := &testItem{id: 2}
		l.PushBack(a)
		l.PushBack(b)
		allocs := testing.AllocsPerRun(1_000, func() {
			l.MoveToFront(b)
			l.MoveToBack(b)
		})
		if allocs != 0 {
			t.Fatalf("MoveToFront allocs/op=%.2f want 0", allocs)
		}
	})

	t.Run("PopFrontPushBackLoop", func(t *testing.T) {
		l := NewList(testItemHook)
		x := &testItem{id: 1}
		l.PushBack(x)
		allocs := testing.AllocsPerRun(1_000, func() {
			y := l.PopFront()
			if y == nil {
				t.Fatal("unexpected nil from PopFront")
			}
			l.PushBack(y)
		})
		if allocs != 0 {
			t.Fatalf("PopFront/PushBack allocs/op=%.2f want 0", allocs)
		}
	})

	t.Run("IterTraversal", func(t *testing.T) {
		l := NewList(testItemHook)
		nodes := make([]testItem, 64)
		for i := range nodes {
			nodes[i].id = i
			l.PushBack(&nodes[i])
		}
		allocs := testing.AllocsPerRun(1_000, func() {
			sum := 0
			it := l.Iter()
			for it.Next() {
				sum += it.Value().id
			}
			if sum == -1 {
				t.Fatal("unreachable")
			}
		})
		if allocs != 0 {
			t.Fatalf("Iter allocs/op=%.2f want 0", allocs)
		}
	})

	t.Run("CursorRemoveTraversal", func(t *testing.T) {
		l := NewList(testItemHook)
		nodes := make([]testItem, 64)
		for i := range nodes {
			nodes[i].id = i
		}
		allocs := testing.AllocsPerRun(1_000, func() {
			for i := range nodes {
				l.PushBack(&nodes[i])
			}
			c := l.Cursor()
			for c.Next() {
				c.Remove()
			}
			if l.Len() != 0 {
				t.Fatalf("expected empty list after cursor removals, got len=%d", l.Len())
			}
		})
		if allocs != 0 {
			t.Fatalf("Cursor traversal allocs/op=%.2f want 0", allocs)
		}
	})
}
