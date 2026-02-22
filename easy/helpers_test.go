package easy

import (
	"fmt"
	"strings"
	"testing"

	"iro-go-intrusive/pro"
)

type testItem struct {
	id   int
	hook pro.Hook
}

func testItemHook(x *testItem) *pro.Hook {
	return &x.hook
}

func mustPanicContains(t *testing.T, fn func(), want string) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q", want)
		}
		got := strings.ToLower(fmt.Sprint(r))
		if !strings.Contains(got, strings.ToLower(want)) {
			t.Fatalf("panic=%q does not contain %q", got, want)
		}
	}()
	fn()
}
