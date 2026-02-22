package easy

import "testing"

// Package-internal regression benchmarks.
// Cross-implementation comparisons are in tests/bench_test.go.

func BenchmarkDequeRemoveIf(b *testing.B) {
	d := NewDeque(testItemHook)
	nodes := make([]testItem, 64)
	for i := range nodes {
		nodes[i].id = i
	}

	b.ReportAllocs()
	for b.Loop() {
		for i := range nodes {
			d.PushBack(&nodes[i])
		}
		d.RemoveIf(func(x *testItem) bool { return x.id%2 == 0 })
		d.Clear()
	}
}

func BenchmarkDequeDrain(b *testing.B) {
	d := NewDeque(testItemHook)
	nodes := make([]testItem, 64)
	for i := range nodes {
		nodes[i].id = i
	}

	b.ReportAllocs()
	for b.Loop() {
		for i := range nodes {
			d.PushBack(&nodes[i])
		}
		for range d.Drain() {
		}
	}
}
