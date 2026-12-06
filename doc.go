// Package daifuku is a pure Go, cgo-free terminal UI foundation.
//
// Daifuku is named after daifuku mochi: cute and delicious, small enough
// to hold in one hand. The library aims for the core of ncurses and
// notcurses — screen management, input, color, mouse, and resize — with
// ordinary Go types instead of a C-shaped API.
//
// This package is the whole public API. Terminal control, capability
// sequences, the cell engine, input parsing, and Unicode width live under
// internal/. Programs should not import those packages.
//
// Phase 1 covers raw mode, the alternate screen, a cell buffer with
// diff-based updates, keyboard events, and SIGWINCH. Mouse, terminfo
// queries, real Unicode width, and layered planes are later phases.
// CGO_ENABLED must stay 0; the module does not import C.
package daifuku
