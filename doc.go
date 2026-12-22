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
// The screen is a stack of planes. The root plane is what SetCell and
// SetString draw on. Extra planes clip to their parent, stack by z-order,
// and pass undrawn cells through unless SetBase makes them opaque. Extra
// piles are independent stacks; the compositor paints them in pile order.
// Flush flattens that stack into one grid and still writes only the cells
// that changed.
//
// Linux, macOS, and Windows 10 or newer are supported. A Windows console
// enables virtual-terminal processing and reuses the same sequences. A
// console that cannot do that makes Open return ErrNoVirtualTerminal.
//
// CGO_ENABLED must stay 0; the module does not import C.
package daifuku
