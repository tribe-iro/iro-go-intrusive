package easy

import (
	"iter"

	"iro-go-intrusive/pro"
)

// noCopy is recognized by go vet's copylocks checker.
// See https://pkg.go.dev/cmd/vet#hdr-Copylocks
//
//nolint:unused
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

const (
	uninitializedDequePanic = "easy: uninitialized deque; use easy.NewDeque, easy.NewDequeFromOffset, or Spec.Deque"
	nilPredicatePanic       = "easy: nil predicate"
)

// Deque is an ergonomic front/back wrapper over pro.List.
type Deque[T any] struct {
	l *pro.List[T]
	_ noCopy
}

// NewDeque creates a deque from an accessor.
func NewDeque[T any](accessor func(*T) *pro.Hook) *Deque[T] {
	return NewSpec(accessor).Deque()
}

// NewDequeFromOffset creates a deque from a known hook offset.
func NewDequeFromOffset[T any](offHook uintptr) *Deque[T] {
	return NewSpecFromOffset[T](offHook).Deque()
}

func newDequeFromList[T any](l *pro.List[T]) *Deque[T] {
	if l == nil {
		panic("easy: nil list")
	}
	return &Deque[T]{l: l}
}

func (d *Deque[T]) mustInit() *pro.List[T] {
	if d == nil || d.l == nil {
		panic(uninitializedDequePanic)
	}
	return d.l
}

// Len returns deque length.
func (d *Deque[T]) Len() int {
	return d.mustInit().Len()
}

// Empty reports whether deque has no elements.
func (d *Deque[T]) Empty() bool {
	return d.mustInit().Empty()
}

// Front returns front element or nil when empty.
func (d *Deque[T]) Front() *T {
	return d.mustInit().Front()
}

// Back returns back element or nil when empty.
func (d *Deque[T]) Back() *T {
	return d.mustInit().Back()
}

// PushFront inserts x at front.
func (d *Deque[T]) PushFront(x *T) {
	d.mustInit().PushFront(x)
}

// PushBack inserts x at back.
func (d *Deque[T]) PushBack(x *T) {
	d.mustInit().PushBack(x)
}

// PopFront removes and returns front element.
func (d *Deque[T]) PopFront() *T {
	return d.mustInit().PopFront()
}

// PopBack removes and returns back element.
func (d *Deque[T]) PopBack() *T {
	return d.mustInit().PopBack()
}

// Remove removes x from the deque in O(1).
//
// x must be linked in this deque; use debug mode (-tags=iro_pro_debug)
// to detect misuse such as removing an unlinked element or removing from
// the wrong list.
func (d *Deque[T]) Remove(x *T) {
	d.mustInit().Remove(x)
}

// InsertBefore inserts x before mark.
//
// mark must be linked in this deque. x must not be linked.
func (d *Deque[T]) InsertBefore(mark, x *T) {
	d.mustInit().InsertBefore(mark, x)
}

// InsertAfter inserts x after mark.
//
// mark must be linked in this deque. x must not be linked.
func (d *Deque[T]) InsertAfter(mark, x *T) {
	d.mustInit().InsertAfter(mark, x)
}

// IsLinked reports whether x's hook is currently linked.
//
// With dedicated hooks per list (the intended pattern), this is equivalent to
// "x is a member of this deque."
func (d *Deque[T]) IsLinked(x *T) bool {
	return d.mustInit().IsLinked(x)
}

// Clear removes all elements.
func (d *Deque[T]) Clear() {
	d.mustInit().Clear()
}

// RemoveIf removes elements that satisfy pred and returns removed count.
func (d *Deque[T]) RemoveIf(pred func(*T) bool) int {
	if pred == nil {
		panic(nilPredicatePanic)
	}
	return d.mustInit().RemoveIf(pred)
}

// All returns a forward iterator sequence.
//
// Mutating the deque during iteration is undefined behavior.
func (d *Deque[T]) All() iter.Seq[*T] {
	return d.mustInit().All()
}

// Backward returns a reverse iterator sequence.
//
// Mutating the deque during iteration is undefined behavior.
func (d *Deque[T]) Backward() iter.Seq[*T] {
	return d.mustInit().Backward()
}

// Drain returns a consuming forward sequence that pops elements from the front.
//
// Breaking out of the loop leaves remaining elements in the deque.
func (d *Deque[T]) Drain() iter.Seq[*T] {
	l := d.mustInit()
	return func(yield func(*T) bool) {
		for {
			x := l.PopFront()
			if x == nil {
				return
			}
			if !yield(x) {
				return
			}
		}
	}
}

// UnsafeList exposes the underlying pro list for advanced operations.
func (d *Deque[T]) UnsafeList() *pro.List[T] {
	return d.mustInit()
}
