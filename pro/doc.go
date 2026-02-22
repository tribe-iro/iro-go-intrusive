// Package pro provides a zero-allocation intrusive doubly-linked list.
//
// Types:
//   - [Hook] is embedded as a named field in user structs to provide list linkage.
//   - [List] is a typed doubly-linked list over *T, built with [NewList] or [NewListFromOffset].
//   - [Iterator] is an allocation-free forward iterator (read-only).
//   - [Cursor] is an allocation-free forward iterator that supports removing the current element.
//
// Safety contract:
//   - Misuse in release builds is undefined behavior and may corrupt list state.
//   - The list is not internally synchronized; all access must be externally synchronized.
//   - Use -tags=iro_pro_debug during testing to detect common misuse
//     (double insert, wrong-list remove/move, stale owner, corrupt linked-hook state).
//   - In debug mode, removed hooks are poisoned for diagnostics and may be reinserted.
//   - Lists must be built with [NewList] or [NewListFromOffset]; zero-value List panics on use.
//   - [NewListFromOffset] validates hook offset alignment and in-object bounds.
//   - Iterators/cursors must be built from a list ([List.Iter]/[List.Cursor]); zero values panic on use.
//   - Removing non-current elements during cursor traversal is undefined behavior
//     (not enforced even in debug mode).
//
// This package is the low-level "pro" API. For ergonomic queue/deque wrappers,
// use package easy.
package pro
