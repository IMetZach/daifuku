package daifuku

import (
	"os"
	"time"
)

// Event is a value delivered on Screen.Events. Concrete types are KeyEvent,
// ResizeEvent, SignalEvent, MouseEvent, PasteEvent, FocusEvent, and
// TickEvent.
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

// MouseAction is a press, release, drag, move, or wheel motion.
type MouseAction int

const (
	// MousePress is a button going down.
	MousePress MouseAction = iota
	// MouseRelease is a button going up. The button is known because SGR
	// uses a different final byte for release.
	MouseRelease
	// MouseDrag is motion with a button held.
	MouseDrag
	// MouseMove is motion with no button. It arrives only for MouseAny.
	MouseMove
	// MouseWheel is a scroll notch. The button distinguishes the direction.
	MouseWheel
)

// MouseButton is the button or wheel that changed. MouseMove uses ButtonNone.
type MouseButton int

const (
	// ButtonLeft is the primary button.
	ButtonLeft MouseButton = iota
	// ButtonMiddle is the middle button.
	ButtonMiddle
	// ButtonRight is the secondary button.
	ButtonRight
	// ButtonNone is used for MouseMove, which has no button.
	ButtonNone
	// ButtonWheelUp is a scroll away from the user.
	ButtonWheelUp
	// ButtonWheelDown is a scroll toward the user.
	ButtonWheelDown
	// ButtonWheelLeft is a horizontal scroll to the left.
	ButtonWheelLeft
	// ButtonWheelRight is a horizontal scroll to the right.
	ButtonWheelRight
)

// MouseEvent is an SGR 1006 report. X and Y are zero-based cells.
// Open does not enable tracking; pass WithMouse or this event never arrives.
type MouseEvent struct {
	X, Y   int
	Button MouseButton
	Action MouseAction
	Mod    Mod
}

func (MouseEvent) daifukuEvent() {}

// PasteEvent is the text between bracketed-paste markers.
type PasteEvent struct {
	Text string
}

func (PasteEvent) daifukuEvent() {}

// FocusEvent reports terminal focus when mode 1004 is enabled.
type FocusEvent struct {
	Focused bool
}

func (FocusEvent) daifukuEvent() {}

// TickEvent is a timer pulse. It arrives only after Open with WithTick.
// Time is the instant the tick was delivered.
type TickEvent struct {
	Time time.Time
}

func (TickEvent) daifukuEvent() {}
