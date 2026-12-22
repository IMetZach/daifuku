// Package ui is a set of shared terminal widget primitives for daifuku.
//
// The core module does not import this package. Widgets draw on a plane
// the caller owns, except Modal, which mounts one child plane on a Screen.
// Offer takes one event at a time. The caller decides when to Flush.
// Mouse events are ignored unless the screen was opened with WithMouse.
//
// Styles default to terminal attributes (bold, reverse, dim) and the
// classic ANSI palette. A program that wants a theme passes its own
// Style values. Nothing here is tied to a particular application.
package ui
