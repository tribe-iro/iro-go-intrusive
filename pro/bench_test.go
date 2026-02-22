package pro

import "testing"

// Package-internal regression benchmarks.
// Cross-implementation comparisons are in tests/bench_test.go.

func BenchmarkPushBackRemove(b *testing.B) {
	l := NewList(testItemHook)
	x := &testItem{id: 1}

	b.ReportAllocs()
	for b.Loop() {
		l.PushBack(x)
		l.Remove(x)
	}
}

func BenchmarkPopFrontPushBack(b *testing.B) {
	l := NewList(testItemHook)
	x := &testItem{id: 1}
	l.PushBack(x)

	b.ReportAllocs()
	for b.Loop() {
		y := l.PopFront()
		l.PushBack(y)
	}
}

func BenchmarkIterTraversal(b *testing.B) {
	l := NewList(testItemHook)
	nodes := make([]testItem, 64)
	for i := range nodes {
		nodes[i].id = i
		l.PushBack(&nodes[i])
	}

	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		it := l.Iter()
		for it.Next() {
			sum += it.Value().id
		}
		if sum == -1 {
			b.Fatal("unreachable")
		}
	}
}

func BenchmarkCursorRemoveAll(b *testing.B) {
	l := NewList(testItemHook)
	nodes := make([]testItem, 64)
	for i := range nodes {
		nodes[i].id = i
	}

	b.ReportAllocs()
	for b.Loop() {
		for i := range nodes {
			l.PushBack(&nodes[i])
		}
		c := l.Cursor()
		for c.Next() {
			c.Remove()
		}
	}
}
