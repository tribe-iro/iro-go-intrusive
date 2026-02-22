package easy

import (
	"sync"

	"iro-go-intrusive/pro"
)

const (
	uninitializedSyncDequePanic = "easy: uninitialized sync deque; use easy.NewSyncDeque, easy.NewSyncDequeFromOffset, or Spec.SyncDeque"
	nilWithLockPanic            = "easy: nil WithLock callback"
	nilDrainCallbackPanic       = "easy: nil Drain callback"
)

// SyncDeque is a mutex-protected deque.
type SyncDeque[T any] struct {
	mu sync.Mutex
	d  *Deque[T]
	_  noCopy
}

// NewSyncDeque creates a synchronized deque from an accessor.
func NewSyncDeque[T any](accessor func(*T) *pro.Hook) *SyncDeque[T] {
	return NewSpec(accessor).SyncDeque()
}

// NewSyncDequeFromOffset creates a synchronized deque from a known hook offset.
func NewSyncDequeFromOffset[T any](offHook uintptr) *SyncDeque[T] {
	return NewSpecFromOffset[T](offHook).SyncDeque()
}

func newSyncDequeFromDeque[T any](d *Deque[T]) *SyncDeque[T] {
	if d == nil {
		panic("easy: nil deque")
	}
	return &SyncDeque[T]{d: d}
}

func (d *SyncDeque[T]) mustInit() *Deque[T] {
	if d == nil || d.d == nil {
		panic(uninitializedSyncDequePanic)
	}
	return d.d
}

func (d *SyncDeque[T]) list() *pro.List[T] {
	return d.mustInit().l
}

// Len returns deque length.
func (d *SyncDeque[T]) Len() int {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.Len()
}

// Empty reports whether deque has no elements.
func (d *SyncDeque[T]) Empty() bool {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.Empty()
}

// Front returns front element or nil when empty.
//
// The returned pointer refers to an element that remains in the deque.
// Concurrent access to the element's fields requires separate synchronization.
func (d *SyncDeque[T]) Front() *T {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.Front()
}

// Back returns back element or nil when empty.
//
// The returned pointer refers to an element that remains in the deque.
// Concurrent access to the element's fields requires separate synchronization.
func (d *SyncDeque[T]) Back() *T {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.Back()
}

// PushFront inserts x at front.
func (d *SyncDeque[T]) PushFront(x *T) {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	l.PushFront(x)
}

// PushBack inserts x at back.
func (d *SyncDeque[T]) PushBack(x *T) {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	l.PushBack(x)
}

// PopFront removes and returns front element.
func (d *SyncDeque[T]) PopFront() *T {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.PopFront()
}

// PopBack removes and returns back element.
func (d *SyncDeque[T]) PopBack() *T {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.PopBack()
}

// Remove removes x from the deque in O(1).
//
// x must be linked in this deque; use debug mode (-tags=iro_pro_debug)
// to detect misuse.
func (d *SyncDeque[T]) Remove(x *T) {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	l.Remove(x)
}

// IsLinked reports whether x's hook is currently linked.
func (d *SyncDeque[T]) IsLinked(x *T) bool {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.IsLinked(x)
}

// Clear removes all elements.
func (d *SyncDeque[T]) Clear() {
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	l.Clear()
}

// RemoveIfLocked removes matching elements while holding the deque mutex.
//
// pred must not call SyncDeque methods on d, or it may deadlock.
func (d *SyncDeque[T]) RemoveIfLocked(pred func(*T) bool) int {
	if pred == nil {
		panic(nilPredicatePanic)
	}
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	return l.RemoveIf(pred)
}

// DrainAll pops all elements while holding the mutex and calls fn for each.
//
// fn must not call SyncDeque methods on d, or it may deadlock.
func (d *SyncDeque[T]) DrainAll(fn func(*T)) {
	if fn == nil {
		panic(nilDrainCallbackPanic)
	}
	l := d.list()
	d.mu.Lock()
	defer d.mu.Unlock()
	for {
		x := l.PopFront()
		if x == nil {
			return
		}
		fn(x)
	}
}

// WithLock executes fn while holding the deque mutex.
//
// fn receives the underlying deque wrapper; do not call SyncDeque methods
// from within fn to avoid self-deadlock.
func (d *SyncDeque[T]) WithLock(fn func(*Deque[T])) {
	if fn == nil {
		panic(nilWithLockPanic)
	}
	in := d.mustInit()
	d.mu.Lock()
	defer d.mu.Unlock()
	fn(in)
}
