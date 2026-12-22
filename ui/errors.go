package ui

import "errors"

// ErrNilPlane is returned when a constructor is given a nil plane.
var ErrNilPlane = errors.New("ui: nil plane")

// ErrNilScreen is returned when a constructor is given a nil screen.
var ErrNilScreen = errors.New("ui: nil screen")
