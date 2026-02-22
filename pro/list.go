package pro

import (
	"unsafe"

	"iro-go-intrusive/internal/rawlist"
)

// Hook is embedded as a named field in user structs.
//
// Its fields are intentionally unexported and must never be modified directly.
//
// Hook is a type alias by design so the layout remains centralized in rawlist.
//
//nolint:revive
type Hook = rawlist.Hook

// noCopy is recognized by go vet's copylocks checker.
// See https://pkg.go.dev/cmd/vet#hdr-Copylocks
//
//nolint:unused
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

// List is a typed view over the non-generic pro raw list engine.
type List[T any] struct {
	raw     rawlist.List
	offHook uintptr
	offT    uintptr
	init    bool
	_       noCopy
}

const uninitializedListPanic = "pro: uninitialized list; use pro.NewList or pro.NewListFromOffset"
const nilPredicatePanic = "pro: nil predicate"

func (l *List[T]) mustInit() {
	if l == nil || !l.init {
		panic(uninitializedListPanic)
	}
}

func (l *List[T]) hookOf(x *T) *Hook {
	l.mustInit()
	if x == nil {
		panic("pro: nil item")
	}
	return (*Hook)(unsafe.Add(unsafe.Pointer(x), l.offHook))
}

// hookOfKnown returns the hook for x without nil or init checks.
// The caller must have already called mustInit and verified x != nil.
func (l *List[T]) hookOfKnown(x *T) *Hook {
	return (*Hook)(unsafe.Add(unsafe.Pointer(x), l.offHook))
}

// itemOfKnown returns the item for h without nil or init checks.
// The caller must have already called mustInit and verified h != nil.
func (l *List[T]) itemOfKnown(h *Hook) *T {
	return (*T)(unsafe.Add(unsafe.Pointer(h), l.offT))
}

// negOffset computes the two's complement negation of off.
// unsafe.Add(hookPtr, negOffset(off)) yields the base pointer of the
// containing T, because uintptr addition wraps: hookPtr + (MaxUintptr - off + 1) == hookPtr - off.
func negOffset(off uintptr) uintptr {
	return ^(off - 1)
}

// Len returns the number of items currently in the list.
func (l *List[T]) Len() int {
	l.mustInit()
	return l.raw.Len()
}

// Empty reports whether the list has no items.
func (l *List[T]) Empty() bool {
	l.mustInit()
	return l.raw.Empty()
}

// Front returns the first item or nil if empty.
func (l *List[T]) Front() *T {
	l.mustInit()
	h := l.raw.Front()
	if h == nil {
		return nil
	}
	return l.itemOfKnown(h)
}

// Back returns the last item or nil if empty.
func (l *List[T]) Back() *T {
	l.mustInit()
	h := l.raw.Back()
	if h == nil {
		return nil
	}
	return l.itemOfKnown(h)
}

// PushFront inserts x at the front.
func (l *List[T]) PushFront(x *T) {
	l.mustInit()
	if x == nil {
		panic("pro: nil item")
	}
	l.raw.PushFront(l.hookOfKnown(x))
}

// PushBack inserts x at the back.
func (l *List[T]) PushBack(x *T) {
	l.mustInit()
	if x == nil {
		panic("pro: nil item")
	}
	l.raw.PushBack(l.hookOfKnown(x))
}

// PopFront removes and returns the first item.
func (l *List[T]) PopFront() *T {
	l.mustInit()
	h := l.raw.Front()
	if h == nil {
		return nil
	}
	l.raw.Remove(h)
	return l.itemOfKnown(h)
}

// PopBack removes and returns the last item.
func (l *List[T]) PopBack() *T {
	l.mustInit()
	h := l.raw.Back()
	if h == nil {
		return nil
	}
	l.raw.Remove(h)
	return l.itemOfKnown(h)
}

// InsertBefore inserts x before mark.
func (l *List[T]) InsertBefore(mark, x *T) {
	l.mustInit()
	if mark == nil {
		panic("pro: nil mark")
	}
	if x == nil {
		panic("pro: nil item")
	}
	l.raw.InsertBeforeKnown(l.hookOfKnown(mark), l.hookOfKnown(x))
}

// InsertAfter inserts x after mark.
func (l *List[T]) InsertAfter(mark, x *T) {
	l.mustInit()
	if mark == nil {
		panic("pro: nil mark")
	}
	if x == nil {
		panic("pro: nil item")
	}
	l.raw.InsertAfterKnown(l.hookOfKnown(mark), l.hookOfKnown(x))
}

// Remove removes x from the list.
func (l *List[T]) Remove(x *T) {
	l.mustInit()
	if x == nil {
		panic("pro: nil item")
	}
	l.raw.Remove(l.hookOfKnown(x))
}

// MoveToFront moves x to the front.
func (l *List[T]) MoveToFront(x *T) {
	l.mustInit()
	if x == nil {
		panic("pro: nil item")
	}
	l.raw.MoveToFront(l.hookOfKnown(x))
}

// MoveToBack moves x to the back.
func (l *List[T]) MoveToBack(x *T) {
	l.mustInit()
	if x == nil {
		panic("pro: nil item")
	}
	l.raw.MoveToBack(l.hookOfKnown(x))
}

// IsLinked reports whether x's hook (for this list's offset) is currently linked.
//
// With dedicated hooks per list (the intended pattern), this is equivalent to
// "x is a member of this list." With a shared hook across lists, it only reports
// that the hook is linked somewhere.
func (l *List[T]) IsLinked(x *T) bool {
	l.mustInit()
	if x == nil {
		return false
	}
	return l.hookOfKnown(x).IsLinked()
}

// Clear removes all items from the list.
func (l *List[T]) Clear() {
	l.mustInit()
	for h := l.raw.Front(); h != nil; h = l.raw.Front() {
		l.raw.Remove(h)
	}
}

// RemoveIf removes items that satisfy pred and returns the removed count.
func (l *List[T]) RemoveIf(pred func(*T) bool) int {
	l.mustInit()
	if pred == nil {
		panic(nilPredicatePanic)
	}

	removed := 0
	for h := l.raw.Front(); h != nil; {
		next := l.raw.Next(h)
		if pred(l.itemOfKnown(h)) {
			l.raw.Remove(h)
			removed++
		}
		h = next
	}
	return removed
}
