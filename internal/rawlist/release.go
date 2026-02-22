//go:build !iro_pro_debug

package rawlist

// debugListState is empty in release builds.
type debugListState struct{}

func hookIsLinked(h *Hook) bool {
	return h != nil && h.next != nil
}

func debugOnInit(_ *List) {}

func debugCheckInsert(_ *List, _ *Hook) {}

func debugCheckMark(_ *List, _ *Hook) {}

func debugMarkInserted(_ *List, _ *Hook) {}

func debugCheckRemove(_ *List, _ *Hook) {}

func debugMarkRemoved(_ *List, _ *Hook) {}

func debugCheckMove(_ *List, _ *Hook) {}
