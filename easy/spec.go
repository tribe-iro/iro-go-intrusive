package easy

import "iro-go-intrusive/pro"

const uninitializedSpecPanic = "easy: uninitialized spec; use easy.NewSpec or easy.NewSpecFromOffset"

// Spec stores a validated hook offset for building multiple independent list wrappers.
//
// Create with [NewSpec] or [NewSpecFromOffset]. The zero value is invalid and panics on use.
type Spec[T any] struct {
	offHook uintptr
	init    bool
}

// NewSpec resolves and validates hook offset once from an accessor.
func NewSpec[T any](accessor func(*T) *pro.Hook) Spec[T] {
	return Spec[T]{
		offHook: pro.HookOffsetOf(accessor),
		init:    true,
	}
}

// NewSpecFromOffset builds a spec from a known hook offset.
func NewSpecFromOffset[T any](offHook uintptr) Spec[T] {
	pro.ValidateHookOffset[T](offHook)
	return Spec[T]{
		offHook: offHook,
		init:    true,
	}
}

func (s Spec[T]) mustInit() {
	if !s.init {
		panic(uninitializedSpecPanic)
	}
}

// Offset returns the resolved hook offset for this spec.
func (s Spec[T]) Offset() uintptr {
	s.mustInit()
	return s.offHook
}

// List builds a raw pro list from this spec.
func (s Spec[T]) List() *pro.List[T] {
	s.mustInit()
	return pro.NewListFromOffset[T](s.offHook)
}

// Deque builds a deque wrapper from this spec.
func (s Spec[T]) Deque() *Deque[T] {
	return newDequeFromList(s.List())
}

// Queue builds a queue wrapper from this spec.
func (s Spec[T]) Queue() *Queue[T] {
	return newQueueFromDeque(s.Deque())
}

// SyncDeque builds a synchronized deque wrapper from this spec.
func (s Spec[T]) SyncDeque() *SyncDeque[T] {
	return newSyncDequeFromDeque(s.Deque())
}

// SyncQueue builds a synchronized queue wrapper from this spec.
func (s Spec[T]) SyncQueue() *SyncQueue[T] {
	return newSyncQueueFromQueue(s.Queue())
}
