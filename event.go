package daifuku

import "os"

// Event is a value delivered on Screen.Events. Concrete types are KeyEvent,
// ResizeEvent, and SignalEvent.
type Event interface {
	daifukuEvent()
}

// KeyEvent is a decoded keypress.
type KeyEvent struct {
	Key Key
}

func (KeyEvent) daifukuEvent() {}

// ResizeEvent is a terminal size change, in cells. The screen's buffer has
// already been resized; the program should redraw and Flush. Width and
// height are the new size. Content that still fits is kept, but the next
// Flush clears the physical screen because emulator reflow is not diffed.
type ResizeEvent struct {
	Width  int
	Height int
}

func (ResizeEvent) daifukuEvent() {}

// SignalEvent is SIGINT or SIGTERM. The terminal has already been restored
// by the time this event is delivered. The program should exit without
// drawing further. Flush after this returns ErrClosed.
type SignalEvent struct {
	Signal os.Signal
}

func (SignalEvent) daifukuEvent() {}
