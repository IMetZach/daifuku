package widgets

import "errors"

// ErrNilPlane is returned when a constructor is given a nil plane.
var ErrNilPlane = errors.New("widgets: nil plane")

// ErrEmpty is returned when a widget requires content and none was given.
var ErrEmpty = errors.New("widgets: empty")
