package easy

import (
	"iter"

	"iro-go-intrusive/pro"
)

const uninitializedQueuePanic = "easy: uninitialized queue; use easy.NewQueue, easy.NewQueueFromOffset, or Spec.Queue"

// Queue is a FIFO wrapper over Deque.
type Queue[T any] struct {
	d *Deque[T]
	_ noCopy
}

// NewQueue creates a queue from an accessor.
func NewQueue[T any](accessor func(*T) *pro.Hook) *Queue[T] {
	return NewSpec(accessor).Queue()
}

// NewQueueFromOffset creates a queue from a known hook offset.
func NewQueueFromOffset[T any](offHook uintptr) *Queue[T] {
	return NewSpecFromOffset[T](offHook).Queue()
}

func newQueueFromDeque[T any](d *Deque[T]) *Queue[T] {
	if d == nil {
		panic("easy: nil deque")
	}
	return &Queue[T]{d: d}
}

func (q *Queue[T]) mustInit() *Deque[T] {
	if q == nil || q.d == nil {
		panic(uninitializedQueuePanic)
	}
	return q.d
}

func (q *Queue[T]) list() *pro.List[T] {
	return q.mustInit().l
}

// Len returns queue length.
func (q *Queue[T]) Len() int {
	return q.list().Len()
}

// Empty reports whether queue has no elements.
func (q *Queue[T]) Empty() bool {
	return q.list().Empty()
}

// Enqueue appends x to queue tail.
func (q *Queue[T]) Enqueue(x *T) {
	q.list().PushBack(x)
}

// Dequeue removes and returns queue head.
func (q *Queue[T]) Dequeue() *T {
	return q.list().PopFront()
}

// Peek returns queue head without removing it.
func (q *Queue[T]) Peek() *T {
	return q.list().Front()
}

// Remove removes x from the queue in O(1).
//
// x must be linked in this queue; use debug mode (-tags=iro_pro_debug)
// to detect misuse.
func (q *Queue[T]) Remove(x *T) {
	q.list().Remove(x)
}

// IsLinked reports whether x's hook is currently linked.
//
// With dedicated hooks per list (the intended pattern), this is equivalent to
// "x is a member of this queue."
func (q *Queue[T]) IsLinked(x *T) bool {
	return q.list().IsLinked(x)
}

// Clear removes all elements.
func (q *Queue[T]) Clear() {
	q.list().Clear()
}

// RemoveIf removes matching elements and returns removed count.
func (q *Queue[T]) RemoveIf(pred func(*T) bool) int {
	if pred == nil {
		panic(nilPredicatePanic)
	}
	return q.list().RemoveIf(pred)
}

// All returns a forward iterator sequence.
//
// Mutating the queue during iteration is undefined behavior.
func (q *Queue[T]) All() iter.Seq[*T] {
	return q.list().All()
}

// Drain returns a consuming forward sequence that pops elements from the head.
//
// Breaking out of the loop leaves remaining elements in the queue.
func (q *Queue[T]) Drain() iter.Seq[*T] {
	l := q.list()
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

// UnsafeDeque exposes the underlying deque for advanced operations.
func (q *Queue[T]) UnsafeDeque() *Deque[T] {
	return q.mustInit()
}
