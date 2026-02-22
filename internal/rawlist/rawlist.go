package rawlist

// noCopy is recognized by go vet's copylocks checker.
// See https://pkg.go.dev/cmd/vet#hdr-Copylocks
//
// It is embedded as a zero-size field in Hook.
//
//nolint:unused
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

// Hook is the intrusive linkage carried by user objects.
//
// The zero value is an unlinked hook.
type Hook struct {
	next *Hook
	prev *Hook
	_    noCopy
}

// IsLinked reports whether this hook is currently linked.
//
// In release builds, this is true iff next != nil.
// Debug builds may panic on poisoned hooks.
func (h *Hook) IsLinked() bool {
	return hookIsLinked(h)
}

// List is a circular doubly-linked intrusive list over Hook nodes.
//
// It is intentionally non-generic to keep splice logic centralized and tiny.
type List struct {
	sentinel Hook
	len      int
	debug    debugListState
}

// Sentinel returns the list sentinel hook.
//
// This is intended for internal diagnostics and tests.
func (l *List) Sentinel() *Hook {
	return &l.sentinel
}

// NextLink returns the raw next linkage pointer for h.
func NextLink(h *Hook) *Hook {
	if h == nil {
		return nil
	}
	return h.next
}

// PrevLink returns the raw prev linkage pointer for h.
func PrevLink(h *Hook) *Hook {
	if h == nil {
		return nil
	}
	return h.prev
}

// Init initializes the list sentinel.
func (l *List) Init() {
	l.sentinel.next = &l.sentinel
	l.sentinel.prev = &l.sentinel
	l.len = 0
	debugOnInit(l)
}

// Len returns the number of linked hooks.
func (l *List) Len() int {
	return l.len
}

// Empty reports whether the list is empty.
func (l *List) Empty() bool {
	return l.len == 0
}

// Front returns the first hook or nil when empty.
func (l *List) Front() *Hook {
	if l.len == 0 {
		return nil
	}
	return l.sentinel.next
}

// Back returns the last hook or nil when empty.
func (l *List) Back() *Hook {
	if l.len == 0 {
		return nil
	}
	return l.sentinel.prev
}

// Next returns the hook after h, or nil when at end.
func (l *List) Next(h *Hook) *Hook {
	if h == nil {
		return nil
	}
	n := h.next
	if n == &l.sentinel {
		return nil
	}
	return n
}

// Prev returns the hook before h, or nil when at beginning.
func (l *List) Prev(h *Hook) *Hook {
	if h == nil {
		return nil
	}
	p := h.prev
	if p == &l.sentinel {
		return nil
	}
	return p
}

// PushFront inserts h at the front.
func (l *List) PushFront(h *Hook) {
	if h == nil {
		panic("pro: nil hook")
	}
	debugCheckInsert(l, h)
	linkBetween(&l.sentinel, l.sentinel.next, h)
	l.len++
	debugMarkInserted(l, h)
}

// PushBack inserts h at the back.
func (l *List) PushBack(h *Hook) {
	if h == nil {
		panic("pro: nil hook")
	}
	debugCheckInsert(l, h)
	linkBetween(l.sentinel.prev, &l.sentinel, h)
	l.len++
	debugMarkInserted(l, h)
}

// PopFront removes and returns the front hook.
func (l *List) PopFront() *Hook {
	front := l.Front()
	if front == nil {
		return nil
	}
	l.Remove(front)
	return front
}

// PopBack removes and returns the back hook.
func (l *List) PopBack() *Hook {
	back := l.Back()
	if back == nil {
		return nil
	}
	l.Remove(back)
	return back
}

// InsertBefore inserts h before mark.
func (l *List) InsertBefore(mark, h *Hook) {
	if mark == nil {
		panic("pro: nil mark")
	}
	if h == nil {
		panic("pro: nil hook")
	}
	debugCheckMark(l, mark)
	debugCheckInsert(l, h)
	linkBetween(mark.prev, mark, h)
	l.len++
	debugMarkInserted(l, h)
}

// InsertBeforeKnown inserts h before mark without nil checks.
//
// mark and h must both be non-nil.
func (l *List) InsertBeforeKnown(mark, h *Hook) {
	debugCheckMark(l, mark)
	debugCheckInsert(l, h)
	linkBetween(mark.prev, mark, h)
	l.len++
	debugMarkInserted(l, h)
}

// InsertAfter inserts h after mark.
func (l *List) InsertAfter(mark, h *Hook) {
	if mark == nil {
		panic("pro: nil mark")
	}
	if h == nil {
		panic("pro: nil hook")
	}
	debugCheckMark(l, mark)
	debugCheckInsert(l, h)
	linkBetween(mark, mark.next, h)
	l.len++
	debugMarkInserted(l, h)
}

// InsertAfterKnown inserts h after mark without nil checks.
//
// mark and h must both be non-nil.
func (l *List) InsertAfterKnown(mark, h *Hook) {
	debugCheckMark(l, mark)
	debugCheckInsert(l, h)
	linkBetween(mark, mark.next, h)
	l.len++
	debugMarkInserted(l, h)
}

// Remove removes h from the list.
func (l *List) Remove(h *Hook) {
	if h == nil {
		panic("pro: nil hook")
	}
	debugCheckRemove(l, h)
	unlink(h)
	l.len--
	h.next = nil
	h.prev = nil
	debugMarkRemoved(l, h)
}

// MoveToFront moves h to the front.
func (l *List) MoveToFront(h *Hook) {
	if h == nil {
		panic("pro: nil hook")
	}
	debugCheckMove(l, h)
	if l.sentinel.next == h {
		return
	}
	unlink(h)
	linkBetween(&l.sentinel, l.sentinel.next, h)
}

// MoveToBack moves h to the back.
func (l *List) MoveToBack(h *Hook) {
	if h == nil {
		panic("pro: nil hook")
	}
	debugCheckMove(l, h)
	if l.sentinel.prev == h {
		return
	}
	unlink(h)
	linkBetween(l.sentinel.prev, &l.sentinel, h)
}

func (l *List) isSentinel(h *Hook) bool {
	return h == &l.sentinel
}

func linkBetween(left, right, h *Hook) {
	h.prev = left
	h.next = right
	left.next = h
	right.prev = h
}

func unlink(h *Hook) {
	h.prev.next = h.next
	h.next.prev = h.prev
}
