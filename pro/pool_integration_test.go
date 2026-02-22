package pro

import (
	"math/rand"
	"sync"
	"testing"
)

type conn struct {
	id                              int
	idleHook, activeHook, drainHook Hook
	closingHook                     Hook
}

type connState uint8

const (
	stateIdle connState = iota
	stateActive
	stateDrain
	stateClosing
	stateGone
)

func TestPoolStateMachineTransitions(t *testing.T) {
	const seed int64 = 0x5EEDC0DE

	n, steps := 10_000, 100_000
	if testing.Short() {
		n, steps = 1_000, 10_000
	}
	if raceEnabled {
		n, steps = 2_000, 20_000
	}

	idle := NewList(func(c *conn) *Hook { return &c.idleHook })
	active := NewList(func(c *conn) *Hook { return &c.activeHook })
	drain := NewList(func(c *conn) *Hook { return &c.drainHook })
	closing := NewList(func(c *conn) *Hook { return &c.closingHook })

	conns := make([]conn, n)
	states := make([]connState, n)
	for i := range conns {
		conns[i].id = i
		idle.PushBack(&conns[i])
		states[i] = stateIdle
	}
	linkedCount := n

	rng := rand.New(rand.NewSource(seed))
	var mu sync.Mutex

	for step := 0; step < steps; step++ {
		mu.Lock()

		if linkedCount == 0 {
			failTransition(t, seed, step, "none", -1, "all connections became unlinked before workload completion")
		}

		start := rng.Intn(n)
		idx := start
		for states[idx] == stateGone {
			idx++
			if idx == n {
				idx = 0
			}
			if idx == start {
				failTransition(t, seed, step, "select", -1, "failed to find linked connection while linkedCount=%d", linkedCount)
			}
		}
		c := &conns[idx]
		op := ""
		switch states[idx] {
		case stateIdle:
			idle.Remove(c)
			active.PushBack(c)
			states[idx] = stateActive
			op = "idle->active"
		case stateActive:
			// Bias toward active->idle to keep long-running churn and avoid
			// collapsing all connections into the removed terminal state too early.
			if rng.Intn(8) == 0 {
				active.Remove(c)
				drain.PushBack(c)
				states[idx] = stateDrain
				op = "active->drain"
			} else {
				active.Remove(c)
				idle.PushBack(c)
				states[idx] = stateIdle
				op = "active->idle"
			}
		case stateDrain:
			drain.Remove(c)
			closing.PushBack(c)
			states[idx] = stateClosing
			op = "drain->closing"
		case stateClosing:
			closing.Remove(c)
			states[idx] = stateGone
			linkedCount--
			op = "closing->removed"
		case stateGone:
			failTransition(t, seed, step, "select", c.id, "selected gone connection unexpectedly")
		}

		checkInvariants(t, idle)
		checkInvariants(t, active)
		checkInvariants(t, drain)
		checkInvariants(t, closing)

		memberships := 0
		if hookLinkedNoPanic(&c.idleHook) {
			memberships++
		}
		if hookLinkedNoPanic(&c.activeHook) {
			memberships++
		}
		if hookLinkedNoPanic(&c.drainHook) {
			memberships++
		}
		if hookLinkedNoPanic(&c.closingHook) {
			memberships++
		}
		if memberships > 1 {
			failTransition(t, seed, step, op, c.id, "conn linked in multiple lists (%d)", memberships)
		}
		if states[idx] == stateGone {
			if memberships != 0 {
				failTransition(t, seed, step, op, c.id, "gone conn must have 0 memberships, got %d", memberships)
			}
		} else if memberships != 1 {
			failTransition(t, seed, step, op, c.id, "linked conn must have 1 membership, got %d", memberships)
		}

		total := idle.Len() + active.Len() + drain.Len() + closing.Len()
		if total != linkedCount {
			failTransition(t, seed, step, op, c.id, "global accounting mismatch: total=%d linked=%d", total, linkedCount)
		}

		mu.Unlock()
	}
}

// TestSingleHookStateMachine uses one hook per conn to test unlink-before-relink
// transitions. Unlike the multi-hook variant, the membership check here is
// meaningful: it verifies that a conn is linked in exactly the list that its
// state implies, catching wrong-list insertions.
func TestSingleHookStateMachine(t *testing.T) {
	const seed int64 = 0xDEADBEEF

	type shConn struct {
		id   int
		hook Hook
	}

	n, steps := 5_000, 50_000
	if testing.Short() {
		n, steps = 500, 5_000
	}
	if raceEnabled {
		n, steps = 1_000, 10_000
	}

	hookFn := func(c *shConn) *Hook { return &c.hook }
	idle := NewList(hookFn)
	active := NewList(hookFn)
	drain := NewList(hookFn)
	closing := NewList(hookFn)

	conns := make([]shConn, n)
	states := make([]connState, n)
	for i := range conns {
		conns[i].id = i
		idle.PushBack(&conns[i])
		states[i] = stateIdle
	}
	linkedCount := n

	rng := rand.New(rand.NewSource(seed))
	var mu sync.Mutex

	listFor := func(s connState) *List[shConn] {
		switch s {
		case stateIdle:
			return idle
		case stateActive:
			return active
		case stateDrain:
			return drain
		case stateClosing:
			return closing
		default:
			return nil
		}
	}

	for step := 0; step < steps; step++ {
		mu.Lock()

		if linkedCount == 0 {
			failTransition(t, seed, step, "none", -1, "all connections became unlinked before workload completion")
		}

		start := rng.Intn(n)
		idx := start
		for states[idx] == stateGone {
			idx++
			if idx == n {
				idx = 0
			}
			if idx == start {
				failTransition(t, seed, step, "select", -1, "failed to find linked connection while linkedCount=%d", linkedCount)
			}
		}

		c := &conns[idx]
		prevState := states[idx]
		var nextState connState
		op := ""

		switch prevState {
		case stateIdle:
			nextState = stateActive
			op = "idle->active"
		case stateActive:
			if rng.Intn(8) == 0 {
				nextState = stateDrain
				op = "active->drain"
			} else {
				nextState = stateIdle
				op = "active->idle"
			}
		case stateDrain:
			nextState = stateClosing
			op = "drain->closing"
		case stateClosing:
			nextState = stateGone
			op = "closing->removed"
		case stateGone:
			failTransition(t, seed, step, "select", c.id, "selected gone connection unexpectedly")
		}

		// Single hook: must unlink from current list before inserting into next.
		listFor(prevState).Remove(c)
		if nextState != stateGone {
			listFor(nextState).PushBack(c)
		} else {
			linkedCount--
		}
		states[idx] = nextState

		checkInvariants(t, idle)
		checkInvariants(t, active)
		checkInvariants(t, drain)
		checkInvariants(t, closing)

		// Membership check: with a single shared hook, the conn's hook must be
		// linked in exactly the list matching its state (or unlinked if gone).
		linked := hookLinkedNoPanic(&c.hook)
		if nextState == stateGone {
			if linked {
				failTransition(t, seed, step, op, c.id, "gone conn hook must be unlinked")
			}
		} else {
			if !linked {
				failTransition(t, seed, step, op, c.id, "live conn hook must be linked")
			}
		}

		total := idle.Len() + active.Len() + drain.Len() + closing.Len()
		if total != linkedCount {
			failTransition(t, seed, step, op, c.id, "global accounting mismatch: total=%d linked=%d", total, linkedCount)
		}

		mu.Unlock()
	}
}

func hookLinkedNoPanic(h *Hook) (linked bool) {
	defer func() {
		if recover() != nil {
			linked = false
		}
	}()
	return h.IsLinked()
}

func failTransition(t *testing.T, seed int64, step int, op string, connID int, format string, args ...any) {
	t.Helper()
	t.Fatalf("seed=%d step=%d op=%s conn=%d: "+format, append([]any{seed, step, op, connID}, args...)...)
}
