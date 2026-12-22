package ui

import "github.com/IMetZach/daifuku"

// Field is one control on a Form. *TextInput, *Select, and *Toggle
// implement Field. A custom type may implement it too.
//
// Bind attaches the field to a plane. Form calls Bind once with a child
// plane it owns. Draw and Offer use that plane. Reset restores the
// default captured when the field was created.
type Field interface {
	Bind(plane *daifuku.Plane) error
	Plane() *daifuku.Plane
	Value() string
	SetValue(string)
	Validate() error
	Error() string
	Reset()
	Draw()
	Offer(daifuku.Event) bool
	SetFocused(bool)
	Focused() bool
}
