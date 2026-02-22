//go:build iro_pro_debug

package pro

import "testing"

func TestDebugMisuseDoubleInsertPanics(t *testing.T) {
	l := NewList(testItemHook)
	x := &testItem{id: 1}
	l.PushBack(x)

	mustPanic(t, func() {
		l.PushBack(x)
	})
}

func TestDebugMisuseRemoveUnlinkedPanics(t *testing.T) {
	l := NewList(testItemHook)
	x := &testItem{id: 1}

	mustPanic(t, func() {
		l.Remove(x)
	})
}

func TestDebugMisuseWrongListRemovePanics(t *testing.T) {
	l1 := NewList(testItemHook)
	l2 := NewList(testItemHook)
	x := &testItem{id: 1}
	l1.PushBack(x)

	mustPanic(t, func() {
		l2.Remove(x)
	})
}

func TestDebugMisuseCursorPanics(t *testing.T) {
	l := NewList(testItemHook)
	x := &testItem{id: 1}
	l.PushBack(x)
	c := l.Cursor()

	mustPanic(t, func() {
		c.Remove()
	})
}

func TestDebugMisuseNonCurrentRemoveDuringCursorTraversalIsDescoped(t *testing.T) {
	l := NewList(testItemHook)
	a := &testItem{id: 1}
	b := &testItem{id: 2}
	l.PushBack(a)
	l.PushBack(b)

	c := l.Cursor()
	if !c.Next() {
		t.Fatalf("expected cursor to have current element")
	}

	// Explicitly de-scoped: debug mode validates ownership/linking, but does not
	// track cursor exclusivity (removing non-current elements during traversal).
	if didPanic(func() { l.Remove(b) }) {
		t.Fatalf("non-current removal during cursor traversal is intentionally not debug-enforced")
	}
}

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("expected panic")
		}
	}()
	fn()
}

func didPanic(fn func()) (panicked bool) {
	defer func() {
		panicked = recover() != nil
	}()
	fn()
	return panicked
}
