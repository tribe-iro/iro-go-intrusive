package pro

import (
	"runtime"
	"runtime/debug"
	"testing"
)

func TestGCStressLowGOGC(t *testing.T) {
	prev := debug.SetGCPercent(1)
	defer debug.SetGCPercent(prev)

	const n = 512
	steps := 25_000
	if testing.Short() {
		steps = 5_000
	}

	l := NewList(testItemHook)
	items := make([]testItem, n)
	linked := make([]bool, n)
	for i := range items {
		items[i].id = i
	}

	modelLen := 0
	for step := 0; step < steps; step++ {
		idx := step % n
		switch step % 7 {
		case 0:
			if !linked[idx] {
				l.PushFront(&items[idx])
				linked[idx] = true
				modelLen++
			}
		case 1:
			if !linked[idx] {
				l.PushBack(&items[idx])
				linked[idx] = true
				modelLen++
			}
		case 2:
			if linked[idx] {
				l.MoveToFront(&items[idx])
			}
		case 3:
			if linked[idx] {
				l.MoveToBack(&items[idx])
			}
		case 4:
			if linked[idx] {
				l.Remove(&items[idx])
				linked[idx] = false
				modelLen--
			}
		case 5:
			if x := l.PopFront(); x != nil {
				linked[x.id] = false
				modelLen--
			}
		case 6:
			if x := l.PopBack(); x != nil {
				linked[x.id] = false
				modelLen--
			}
		}

		if got := l.Len(); got != modelLen {
			t.Fatalf("step=%d Len()=%d want %d", step, got, modelLen)
		}
		if (l.Front() == nil) != (modelLen == 0) {
			t.Fatalf("step=%d Front nil mismatch len=%d", step, modelLen)
		}
		if (l.Back() == nil) != (modelLen == 0) {
			t.Fatalf("step=%d Back nil mismatch len=%d", step, modelLen)
		}

		if step%13 == 0 {
			runtime.GC()
		}
	}
}
