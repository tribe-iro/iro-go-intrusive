package pro

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestSingleLockPatternSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewList(testItemHook)
		items := make([]testItem, 128)
		for i := range items {
			items[i].id = i
		}

		var mu sync.Mutex
		start := make(chan struct{})
		done := make(chan struct{}, 2)

		worker := func(startIdx int) {
			<-start
			for i := startIdx; i < len(items); i += 2 {
				mu.Lock()
				l.PushBack(&items[i])
				mu.Unlock()
			}
			for i := startIdx; i < len(items); i += 2 {
				for {
					mu.Lock()
					x := l.PopFront()
					mu.Unlock()
					if x != nil {
						break
					}
					time.Sleep(time.Nanosecond)
				}
			}
			done <- struct{}{}
		}

		go worker(0)
		go worker(1)
		close(start)
		<-done
		<-done
		synctest.Wait()

		mu.Lock()
		defer mu.Unlock()
		if got := l.Len(); got != 0 {
			t.Fatalf("Len()=%d want 0", got)
		}
	})
}

func TestCrossListLockOrderingPattern(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := NewList(testItemHook)
		b := NewList(testItemHook)

		var muA, muB sync.Mutex
		lockPair := func() func() {
			muA.Lock()
			muB.Lock()
			return func() {
				muB.Unlock()
				muA.Unlock()
			}
		}

		items := make([]testItem, 64)
		for i := range items {
			items[i].id = i
			a.PushBack(&items[i])
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 400 {
				unlock := lockPair()
				if x := a.PopFront(); x != nil {
					b.PushBack(x)
				}
				unlock()
				time.Sleep(time.Nanosecond)
			}
		}()
		go func() {
			defer wg.Done()
			for range 400 {
				unlock := lockPair()
				if x := b.PopFront(); x != nil {
					a.PushBack(x)
				}
				unlock()
				time.Sleep(time.Nanosecond)
			}
		}()
		wg.Wait()
		synctest.Wait()

		unlock := lockPair()
		total := a.Len() + b.Len()
		unlock()
		if total != len(items) {
			t.Fatalf("total items=%d want %d", total, len(items))
		}
	})
}
