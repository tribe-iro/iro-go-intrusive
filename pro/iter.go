package pro

import "iter"

const uninitializedIteratorPanic = "pro: uninitialized iterator; use List.Iter"

func (it *Iterator[T]) mustInit() {
	if it == nil || it.l == nil {
		panic(uninitializedIteratorPanic)
	}
	it.l.mustInit()
}

// All returns a forward sequence over list elements.
//
// Mutating the list during iteration is undefined behavior.
func (l *List[T]) All() iter.Seq[*T] {
	l.mustInit()
	return func(yield func(*T) bool) {
		for h := l.raw.Front(); h != nil; h = l.raw.Next(h) {
			if !yield(l.itemOfKnown(h)) {
				return
			}
		}
	}
}

// Backward returns a reverse sequence over list elements.
//
// Mutating the list during iteration is undefined behavior.
func (l *List[T]) Backward() iter.Seq[*T] {
	l.mustInit()
	return func(yield func(*T) bool) {
		for h := l.raw.Back(); h != nil; h = l.raw.Prev(h) {
			if !yield(l.itemOfKnown(h)) {
				return
			}
		}
	}
}

// Iterator is an allocation-free forward iterator.
//
// Unlike Cursor, Iterator is read-only and has no Remove method, so it does
// not need a valid field to track intermediate remove state.
type Iterator[T any] struct {
	l    *List[T]
	cur  *Hook
	next *Hook
}

// Iter builds a forward allocation-free iterator.
func (l *List[T]) Iter() Iterator[T] {
	l.mustInit()
	return Iterator[T]{
		l:    l,
		next: l.raw.Front(),
	}
}

// Next advances the iterator.
func (it *Iterator[T]) Next() bool {
	it.mustInit()
	if it.next == nil {
		it.cur = nil
		return false
	}
	it.cur = it.next
	it.next = it.l.raw.Next(it.cur)
	return true
}

// Value returns the current element, or nil when iterator is invalid.
func (it *Iterator[T]) Value() *T {
	it.mustInit()
	if it.cur == nil {
		return nil
	}
	return it.l.itemOfKnown(it.cur)
}
