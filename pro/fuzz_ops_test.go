package pro

import (
	"slices"
	"testing"
)

func FuzzListOps(f *testing.F) {
	// Seed corpus uses pairs of bytes: first selects op+idx, second selects markPos.
	f.Add([]byte{0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7})
	f.Add([]byte{7, 50, 6, 100, 5, 150, 4, 200, 3, 30, 2, 60, 1, 90, 0, 120})
	f.Add([]byte{1, 0, 1, 1, 1, 2, 2, 3, 2, 4, 2, 5, 3, 6, 3, 7, 3, 8})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			return
		}

		const n = 32
		nodes := make([]testItem, n)
		for i := range nodes {
			nodes[i].id = i
		}

		l := NewList(testItemHook)
		model := make([]int, 0, n)
		linked := make([]bool, n)

		// Consume two bytes per step: b0 selects op+idx, b1 provides
		// independent entropy for mark position in InsertBefore/InsertAfter.
		for i := 0; i+1 < len(data); i += 2 {
			b0, b1 := data[i], data[i+1]
			op := int(b0 % 9)
			idx := int(b0>>4) % n

			switch op {
			case 0: // push front
				if !linked[idx] {
					l.PushFront(&nodes[idx])
					model = append([]int{idx}, model...)
					linked[idx] = true
				}
			case 1: // push back
				if !linked[idx] {
					l.PushBack(&nodes[idx])
					model = append(model, idx)
					linked[idx] = true
				}
			case 2: // remove existing
				if linked[idx] {
					l.Remove(&nodes[idx])
					model = removeAtValue(model, idx)
					linked[idx] = false
				}
			case 3: // move to front
				if linked[idx] {
					l.MoveToFront(&nodes[idx])
					model = removeAtValue(model, idx)
					model = append([]int{idx}, model...)
				}
			case 4: // move to back
				if linked[idx] {
					l.MoveToBack(&nodes[idx])
					model = removeAtValue(model, idx)
					model = append(model, idx)
				}
			case 5: // pop front
				if len(model) > 0 {
					x := l.PopFront()
					if x == nil {
						t.Fatalf("PopFront returned nil with non-empty model")
					}
					if model[0] != x.id {
						t.Fatalf("PopFront mismatch: got=%d want=%d", x.id, model[0])
					}
					linked[x.id] = false
					model = model[1:]
				}
			case 6: // pop back
				if len(model) > 0 {
					x := l.PopBack()
					if x == nil {
						t.Fatalf("PopBack returned nil with non-empty model")
					}
					want := model[len(model)-1]
					if want != x.id {
						t.Fatalf("PopBack mismatch: got=%d want=%d", x.id, want)
					}
					linked[x.id] = false
					model = model[:len(model)-1]
				}
			case 7: // insert before (b1 independently selects mark position)
				if !linked[idx] && len(model) > 0 {
					markPos := int(b1) % len(model)
					mark := model[markPos]
					l.InsertBefore(&nodes[mark], &nodes[idx])
					model = insertAt(model, markPos, idx)
					linked[idx] = true
				}
			case 8: // insert after (b1 independently selects mark position)
				if !linked[idx] && len(model) > 0 {
					markPos := int(b1) % len(model)
					mark := model[markPos]
					l.InsertAfter(&nodes[mark], &nodes[idx])
					model = insertAt(model, markPos+1, idx)
					linked[idx] = true
				}
			}

			checkInvariants(t, l)
			if got := orderOf(l); !slices.Equal(got, model) {
				t.Fatalf("order mismatch: got=%v want=%v", got, model)
			}
		}
	})
}

func removeAtValue(model []int, v int) []int {
	for i := range model {
		if model[i] == v {
			return append(model[:i], model[i+1:]...)
		}
	}
	return model
}

func insertAt(model []int, pos, v int) []int {
	model = append(model, 0)
	copy(model[pos+1:], model[pos:])
	model[pos] = v
	return model
}
