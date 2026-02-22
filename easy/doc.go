// Package easy provides ergonomic wrappers over pro intrusive lists for common queue/deque use.
//
// Types:
//   - [Spec] resolves hook offset once and builds any number of independent wrappers.
//   - [Deque] is a double-ended queue with O(1) Remove, InsertBefore/InsertAfter, and IsLinked.
//   - [Queue] is a FIFO subset of Deque: Enqueue, Dequeue, Peek, Remove, IsLinked.
//   - [SyncDeque] and [SyncQueue] are mutex-protected versions of Deque and Queue.
//
// Design goals:
//   - Keep steady-state operations allocation-free.
//   - Preserve pro performance characteristics (typically single-digit to low-double-digit
//     nanoseconds of wrapper overhead per operation, workload dependent).
//   - Expose a smaller, easier API for common patterns.
//
// Safety contract:
//   - Zero-value Spec/Deque/Queue/SyncDeque/SyncQueue values panic on use.
//   - Deque and Queue are not internally synchronized; all access must be externally synchronized.
//   - SyncDeque and SyncQueue provide single-structure mutex protection only.
//     Methods returning *T pointers (Front, Back, Peek) return references to live list members;
//     concurrent access to the element's fields requires separate synchronization.
//   - Iteration methods ([Deque.All], [Deque.Backward], [Queue.All]) inherit package pro's
//     contract: mutating the underlying list during iteration is undefined behavior.
//   - Debug-mode guarantees are inherited from package pro (-tags=iro_pro_debug).
//
// This package is the ergonomic API. For low-level intrusive control, use package pro.
package easy
