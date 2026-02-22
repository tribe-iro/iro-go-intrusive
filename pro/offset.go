package pro

import "unsafe"

// NewList builds a typed pro list by discovering hook offset through accessor.
//
// It panics if the accessor does not produce a stable in-object Hook pointer.
func NewList[T any](accessor func(*T) *Hook) *List[T] {
	return NewListFromOffset[T](HookOffsetOf(accessor))
}

// HookOffsetOf resolves the offset of Hook in T from an accessor.
//
// It panics if accessor is nil, returns nil, or produces unstable/non-object pointers.
func HookOffsetOf[T any](accessor func(*T) *Hook) uintptr {
	if accessor == nil {
		panic("pro: nil accessor")
	}

	a := new(T)
	b := new(T)
	if unsafe.Pointer(a) == unsafe.Pointer(b) {
		panic("pro: expected distinct allocations")
	}

	ha := accessor(a)
	hb := accessor(b)
	if ha == nil || hb == nil {
		panic("pro: accessor returned nil hook")
	}

	offA := hookOffset(a, ha)
	offB := hookOffset(b, hb)
	if offA != offB {
		panic("pro: accessor returned unstable hook offset")
	}
	if offA%unsafe.Alignof(Hook{}) != 0 {
		panic("pro: hook offset alignment mismatch")
	}
	ValidateHookOffset[T](offA)

	return offA
}

// ValidateHookOffset validates Hook offset alignment and in-object bounds for T.
func ValidateHookOffset[T any](offHook uintptr) {
	if offHook%unsafe.Alignof(Hook{}) != 0 {
		panic("pro: invalid hook offset alignment")
	}
	var zero T
	sizeT := unsafe.Sizeof(zero)
	sizeHook := unsafe.Sizeof(Hook{})
	if offHook > sizeT || sizeHook > sizeT-offHook {
		panic("pro: invalid hook offset bounds")
	}
}

// NewListFromOffset builds a typed pro list from a known hook offset.
func NewListFromOffset[T any](offHook uintptr) *List[T] {
	ValidateHookOffset[T](offHook)

	l := &List[T]{
		offHook: offHook,
		offT:    negOffset(offHook),
		init:    true,
	}
	l.raw.Init()
	return l
}

func hookOffset[T any](obj *T, h *Hook) uintptr {
	base := uintptr(unsafe.Pointer(obj))
	hook := uintptr(unsafe.Pointer(h))
	sz := unsafe.Sizeof(*obj)
	end := base + sz
	if end < base {
		panic("pro: object size overflow")
	}
	if hook < base || hook >= end {
		panic("pro: hook pointer not within object")
	}
	return hook - base
}
