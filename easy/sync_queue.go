package easy

import (
	"sync"

	"iro-go-intrusive/pro"
)

const uninitializedSyncQueuePanic = "easy: uninitialized sync queue; use easy.NewSyncQueue, easy.NewSyncQueueFromOffset, or Spec.SyncQueue"

// SyncQueue is a mutex-protected FIFO queue.
type SyncQueue[T any] struct {
	mu sync.Mutex
	q  *Queue[T]
	_  noCopy
}

// NewSyncQueue creates a synchronized queue from an accessor.
func NewSyncQueue[T any](accessor func(*T) *pro.Hook) *SyncQueue[T] {
	return NewSpec(accessor).SyncQueue()
}

// NewSyncQueueFromOffset creates a synchronized queue from a known hook offset.
func NewSyncQueueFromOffset[T any](offHook uintptr) *SyncQueue[T] {
	return NewSpecFromOffset[T](offHook).SyncQueue()
}

func newSyncQueueFromQueue[T any](q *Queue[T]) *SyncQueue[T] {
	if q == nil {
		panic("easy: nil queue")
	}
	return &SyncQueue[T]{q: q}
}

func (q *SyncQueue[T]) mustInit() *Queue[T] {
	if q == nil || q.q == nil {
		panic(uninitializedSyncQueuePanic)
	}
	return q.q
}

func (q *SyncQueue[T]) list() *pro.List[T] {
	return q.mustInit().d.l
}

// Len returns queue length.
func (q *SyncQueue[T]) Len() int {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	return l.Len()
}

// Empty reports whether queue has no elements.
func (q *SyncQueue[T]) Empty() bool {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	return l.Empty()
}

// Enqueue appends x to queue tail.
func (q *SyncQueue[T]) Enqueue(x *T) {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	l.PushBack(x)
}

// Dequeue removes and returns queue head.
func (q *SyncQueue[T]) Dequeue() *T {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	return l.PopFront()
}

// Peek returns queue head without removing it.
//
// The returned pointer refers to an element that remains in the queue.
// Concurrent access to the element's fields requires separate synchronization.
func (q *SyncQueue[T]) Peek() *T {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	return l.Front()
}

// Remove removes x from the queue in O(1).
//
// x must be linked in this queue; use debug mode (-tags=iro_pro_debug)
// to detect misuse.
func (q *SyncQueue[T]) Remove(x *T) {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	l.Remove(x)
}

// IsLinked reports whether x's hook is currently linked.
func (q *SyncQueue[T]) IsLinked(x *T) bool {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	return l.IsLinked(x)
}

// Clear removes all elements.
func (q *SyncQueue[T]) Clear() {
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	l.Clear()
}

// RemoveIfLocked removes matching elements while holding the queue mutex.
//
// pred must not call SyncQueue methods on q, or it may deadlock.
func (q *SyncQueue[T]) RemoveIfLocked(pred func(*T) bool) int {
	if pred == nil {
		panic(nilPredicatePanic)
	}
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	return l.RemoveIf(pred)
}

// DrainAll pops all elements while holding the mutex and calls fn for each.
//
// fn must not call SyncQueue methods on q, or it may deadlock.
func (q *SyncQueue[T]) DrainAll(fn func(*T)) {
	if fn == nil {
		panic(nilDrainCallbackPanic)
	}
	l := q.list()
	q.mu.Lock()
	defer q.mu.Unlock()
	for {
		x := l.PopFront()
		if x == nil {
			return
		}
		fn(x)
	}
}

// WithLock executes fn while holding the queue mutex.
//
// fn receives the underlying queue wrapper; do not call SyncQueue methods
// from within fn to avoid self-deadlock.
func (q *SyncQueue[T]) WithLock(fn func(*Queue[T])) {
	if fn == nil {
		panic(nilWithLockPanic)
	}
	in := q.mustInit()
	q.mu.Lock()
	defer q.mu.Unlock()
	fn(in)
}
