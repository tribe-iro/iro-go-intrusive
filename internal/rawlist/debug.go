//go:build iro_pro_debug

package rawlist

import "sync"

// debugListState holds per-list debug synchronization.
type debugListState struct {
	mu sync.Mutex
}

// Global map for cross-list ownership lookups (e.g. detecting wrong-list remove).
// Guarded by globalDebugMu. Per-list operations acquire the list's debug.mu
// first, then globalDebugMu briefly for map reads/writes.
var (
	globalDebugMu sync.Mutex
	debugMeta     = map[*Hook]debugHookState{}
	poison        Hook
)

type debugHookState struct {
	linked bool
	owner  *List
}

func hookIsLinked(h *Hook) bool {
	if h == nil {
		return false
	}
	// Poisoned hooks are unlinked (poisoning is applied by debugMarkRemoved).
	if h.next == &poison || h.prev == &poison {
		return false
	}
	if h.next == nil {
		if h.prev != nil {
			panic("pro(debug): corrupt hook (prev set while next nil)")
		}
		return false
	}
	if h.prev == nil {
		panic("pro(debug): corrupt hook (next set while prev nil)")
	}
	return true
}

func debugOnInit(_ *List) {}

func debugCheckInsert(l *List, h *Hook) {
	if h == &poison {
		panic("pro(debug): poison hook cannot be inserted")
	}

	l.debug.mu.Lock()
	defer l.debug.mu.Unlock()

	globalDebugMu.Lock()
	st := debugMeta[h]
	globalDebugMu.Unlock()

	if st.linked {
		panic("pro(debug): double insert")
	}
	if st.owner != nil {
		panic("pro(debug): hook has stale owner")
	}

	if !(h.next == nil && h.prev == nil) && !(h.next == &poison && h.prev == &poison) {
		panic("pro(debug): hook not in a valid unlinked state")
	}
}

func debugCheckMark(l *List, mark *Hook) {
	if mark == &poison {
		panic("pro(debug): poisoned mark hook")
	}
	if l.isSentinel(mark) {
		return
	}

	l.debug.mu.Lock()
	defer l.debug.mu.Unlock()

	globalDebugMu.Lock()
	st, ok := debugMeta[mark]
	globalDebugMu.Unlock()

	if !ok || !st.linked || st.owner != l {
		panic("pro(debug): mark hook is not linked in this list")
	}
}

func debugMarkInserted(l *List, h *Hook) {
	l.debug.mu.Lock()
	defer l.debug.mu.Unlock()
	globalDebugMu.Lock()
	defer globalDebugMu.Unlock()

	st := debugMeta[h]
	st.linked = true
	st.owner = l
	debugMeta[h] = st
}

func debugCheckRemove(l *List, h *Hook) {
	debugCheckOwnedLinked(l, h, "remove")
}

func debugMarkRemoved(l *List, h *Hook) {
	l.debug.mu.Lock()
	defer l.debug.mu.Unlock()
	globalDebugMu.Lock()
	defer globalDebugMu.Unlock()

	delete(debugMeta, h)

	h.next = &poison
	h.prev = &poison
}

func debugCheckMove(l *List, h *Hook) {
	debugCheckOwnedLinked(l, h, "move")
}

func debugCheckOwnedLinked(l *List, h *Hook, op string) {
	if h == &poison {
		panic("pro(debug): poisoned hook")
	}

	l.debug.mu.Lock()
	defer l.debug.mu.Unlock()

	globalDebugMu.Lock()
	st, ok := debugMeta[h]
	globalDebugMu.Unlock()

	if !ok || !st.linked {
		panic("pro(debug): " + op + " on unlinked hook")
	}
	if st.owner != l {
		panic("pro(debug): " + op + " from wrong list")
	}
	if h.next == nil || h.prev == nil {
		panic("pro(debug): linked hook has nil links")
	}
	if h.next == &poison || h.prev == &poison {
		panic("pro(debug): linked hook is poisoned")
	}
}
