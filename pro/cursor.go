package pro

const uninitializedCursorPanic = "pro: uninitialized cursor; use List.Cursor"

func (c *Cursor[T]) mustInit() {
	if c == nil || c.l == nil {
		panic(uninitializedCursorPanic)
	}
	c.l.mustInit()
}

// Cursor supports safe removal of the current element during traversal.
type Cursor[T any] struct {
	l     *List[T]
	cur   *Hook
	next  *Hook
	valid bool
}

// Cursor returns a traversal cursor.
func (l *List[T]) Cursor() Cursor[T] {
	l.mustInit()
	return Cursor[T]{
		l:    l,
		next: l.raw.Front(),
	}
}

// Next advances to the next element.
func (c *Cursor[T]) Next() bool {
	c.mustInit()
	if c.next == nil {
		c.cur = nil
		c.valid = false
		return false
	}
	c.cur = c.next
	c.next = c.l.raw.Next(c.cur)
	c.valid = true
	return true
}

// Value returns the current element.
func (c *Cursor[T]) Value() *T {
	c.mustInit()
	if !c.valid || c.cur == nil {
		return nil
	}
	return c.l.itemOfKnown(c.cur)
}

// Remove removes the current element and keeps traversal state valid.
//
// Only the current element may be removed. Removing non-current elements
// from the list during cursor traversal invalidates the cursor and is
// undefined behavior (not enforced even in debug mode).
func (c *Cursor[T]) Remove() {
	c.mustInit()
	if !c.valid || c.cur == nil {
		panic("pro: cursor remove without current element")
	}
	c.l.raw.Remove(c.cur)
	c.cur = nil
	c.valid = false
}
