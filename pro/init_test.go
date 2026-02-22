package pro

import (
	"strings"
	"testing"
)

type initItem struct {
	hook Hook
}

func TestListZeroValuePanicsWithExplicitMessage(t *testing.T) {
	var l List[initItem]
	mustPanicContains(t, func() { l.Len() }, "pro: uninitialized list")
	mustPanicContains(t, func() { l.PushBack(&initItem{}) }, "pro: uninitialized list")
}

func TestListNilReceiverPanicsWithExplicitMessage(t *testing.T) {
	var l *List[initItem]
	mustPanicContains(t, func() { l.Empty() }, "pro: uninitialized list")
}

func TestIteratorZeroValuePanicsWithExplicitMessage(t *testing.T) {
	var it Iterator[initItem]
	mustPanicContains(t, func() { it.Next() }, "pro: uninitialized iterator")
}

func TestCursorZeroValuePanicsWithExplicitMessage(t *testing.T) {
	var c Cursor[initItem]
	mustPanicContains(t, func() { c.Next() }, "pro: uninitialized cursor")
}

func mustPanicContains(t *testing.T, fn func(), want string) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q", want)
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("panic type=%T; expected string containing %q", r, want)
		}
		if !strings.Contains(msg, want) {
			t.Fatalf("panic %q does not contain %q", msg, want)
		}
	}()
	fn()
}
