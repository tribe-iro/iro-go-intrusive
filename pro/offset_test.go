package pro

import (
	"testing"
	"unsafe"
)

type offsetBoundsItem struct {
	hook Hook
}

type offsetFrontItem struct {
	hook Hook
	pad  [7]byte
	id   int
}

type offsetMiddleItem struct {
	prefix [9]byte
	hook   Hook
	id     int64
}

type offsetTailItem struct {
	id     int64
	suffix [3]uint16
	hook   Hook
}

type offsetRoundTripItem struct {
	prefix [17]byte
	hook   Hook
	suffix [23]byte
	id     int
}

func offsetFrontHook(x *offsetFrontItem) *Hook         { return &x.hook }
func offsetMiddleHook(x *offsetMiddleItem) *Hook       { return &x.hook }
func offsetTailHook(x *offsetTailItem) *Hook           { return &x.hook }
func offsetRoundTripHook(x *offsetRoundTripItem) *Hook { return &x.hook }

func TestHookOffsetOfMatchesUnsafeOffsetAcrossLayouts(t *testing.T) {
	if got, want := HookOffsetOf(offsetFrontHook), unsafe.Offsetof(offsetFrontItem{}.hook); got != want {
		t.Fatalf("front hook offset=%d want %d", got, want)
	}
	if got, want := HookOffsetOf(offsetMiddleHook), unsafe.Offsetof(offsetMiddleItem{}.hook); got != want {
		t.Fatalf("middle hook offset=%d want %d", got, want)
	}
	if got, want := HookOffsetOf(offsetTailHook), unsafe.Offsetof(offsetTailItem{}.hook); got != want {
		t.Fatalf("tail hook offset=%d want %d", got, want)
	}
}

func TestNewListFromOffsetRoundTripsPointers(t *testing.T) {
	off := unsafe.Offsetof(offsetRoundTripItem{}.hook)
	l := NewListFromOffset[offsetRoundTripItem](off)
	items := []offsetRoundTripItem{{id: 1}, {id: 2}, {id: 3}}

	l.PushBack(&items[0])
	l.PushBack(&items[1])
	l.PushFront(&items[2])
	checkInvariants(t, l)

	if got := l.Front(); got != &items[2] {
		t.Fatalf("Front()=%p want %p", got, &items[2])
	}
	if got := l.Back(); got != &items[1] {
		t.Fatalf("Back()=%p want %p", got, &items[1])
	}
	if got := l.PopFront(); got != &items[2] {
		t.Fatalf("PopFront()=%p want %p", got, &items[2])
	}
	if got := l.PopBack(); got != &items[1] {
		t.Fatalf("PopBack()=%p want %p", got, &items[1])
	}
	if got := l.PopFront(); got != &items[0] {
		t.Fatalf("PopFront()=%p want %p", got, &items[0])
	}
}

func TestNewListFromOffsetSupportsZeroHookOffset(t *testing.T) {
	off := unsafe.Offsetof(offsetFrontItem{}.hook)
	if off != 0 {
		t.Fatalf("expected zero hook offset, got %d", off)
	}

	l := NewListFromOffset[offsetFrontItem](off)
	items := []offsetFrontItem{{id: 1}, {id: 2}}
	l.PushBack(&items[0])
	l.PushBack(&items[1])

	if got := l.PopFront(); got != &items[0] {
		t.Fatalf("PopFront()=%p want %p", got, &items[0])
	}
	if got := l.PopFront(); got != &items[1] {
		t.Fatalf("PopFront()=%p want %p", got, &items[1])
	}
}

func TestHookOffsetOfRejectsNilAccessor(t *testing.T) {
	mustPanicContains(t, func() { HookOffsetOf[offsetBoundsItem](nil) }, "pro: nil accessor")
}

func TestHookOffsetOfRejectsNilHook(t *testing.T) {
	type nilHookItem struct {
		hook Hook
	}
	mustPanicContains(t, func() {
		HookOffsetOf(func(*nilHookItem) *Hook { return nil })
	}, "pro: accessor returned nil hook")
}

func TestHookOffsetOfRejectsUnstableOffset(t *testing.T) {
	type unstableHookItem struct {
		first  Hook
		second Hook
	}

	toggle := false
	mustPanicContains(t, func() {
		HookOffsetOf(func(x *unstableHookItem) *Hook {
			toggle = !toggle
			if toggle {
				return &x.first
			}
			return &x.second
		})
	}, "pro: accessor returned unstable hook offset")
}

func TestHookOffsetOfRejectsOutOfObjectHook(t *testing.T) {
	type foreignHookItem struct {
		hook Hook
	}
	var foreign Hook
	mustPanicContains(t, func() {
		HookOffsetOf(func(*foreignHookItem) *Hook { return &foreign })
	}, "pro: hook pointer not within object")
}

func TestValidateHookOffsetRejectsMisalignedOffset(t *testing.T) {
	type alignedItem struct {
		hook Hook
	}
	mustPanicContains(t, func() {
		ValidateHookOffset[alignedItem](unsafe.Offsetof(alignedItem{}.hook) + 1)
	}, "pro: invalid hook offset alignment")
}

func TestNewListFromOffsetRejectsOutOfBoundsAlignedOffset(t *testing.T) {
	off := unsafe.Sizeof(offsetBoundsItem{})
	mustPanicContains(t, func() { NewListFromOffset[offsetBoundsItem](off) }, "pro: invalid hook offset bounds")
}

func TestNewListFromOffsetRejectsBoundsForZeroSizeType(t *testing.T) {
	type empty struct{}
	mustPanicContains(t, func() { NewListFromOffset[empty](0) }, "pro: invalid hook offset bounds")
}

func TestNegOffsetRoundTrip(t *testing.T) {
	var buf [256]byte
	base := unsafe.Pointer(&buf[0])
	offs := []uintptr{0, 1, 2, 7, 16, 63, 127, 255}
	for _, off := range offs {
		got := unsafe.Add(unsafe.Add(base, off), negOffset(off))
		if got != base {
			t.Fatalf("round-trip failed for off=%d: got=%p want %p", off, got, base)
		}
	}
}
