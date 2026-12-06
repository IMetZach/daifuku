package input

import "strconv"

// MouseAction is what the pointer did.
type MouseAction uint8

const (
	MousePress MouseAction = iota
	MouseRelease
	MouseDrag
	MouseMove
	MouseWheel
)

// MouseButton is the button or wheel involved. MouseMove uses ButtonNone.
type MouseButton uint8

const (
	ButtonLeft MouseButton = iota
	ButtonMiddle
	ButtonRight
	ButtonNone
	ButtonWheelUp
	ButtonWheelDown
	ButtonWheelLeft
	ButtonWheelRight
)

// Mouse is one SGR 1006 report. X and Y are zero-based cells.
type Mouse struct {
	X, Y   int
	Button MouseButton
	Action MouseAction
	Mod    Mod
}

func decodeSGRMouse(body []byte, final byte) (Mouse, bool) {
	if len(body) == 0 || body[0] != '<' || (final != 'M' && final != 'm') {
		return Mouse{}, false
	}
	nums, ok := splitParams(body[1:])
	if !ok || len(nums) < 3 {
		return Mouse{}, false
	}
	cb := nums[0]
	var mod Mod
	if cb&4 != 0 {
		mod |= ModShift
	}
	if cb&8 != 0 {
		mod |= ModAlt
	}
	if cb&16 != 0 {
		mod |= ModCtrl
	}
	m := Mouse{X: nums[1] - 1, Y: nums[2] - 1, Mod: mod}
	if m.X < 0 {
		m.X = 0
	}
	if m.Y < 0 {
		m.Y = 0
	}
	if cb&64 != 0 {
		m.Action = MouseWheel
		switch cb & 3 {
		case 0:
			m.Button = ButtonWheelUp
		case 1:
			m.Button = ButtonWheelDown
		case 2:
			m.Button = ButtonWheelLeft
		default:
			m.Button = ButtonWheelRight
		}
		return m, true
	}
	btn := MouseButton(cb & 3)
	motion := cb&32 != 0
	switch {
	case motion && btn == ButtonNone:
		m.Action = MouseMove
		m.Button = ButtonNone
	case motion:
		m.Action = MouseDrag
		m.Button = btn
	case final == 'm':
		m.Action = MouseRelease
		m.Button = btn
	default:
		m.Action = MousePress
		m.Button = btn
	}
	return m, true
}

// Report is one decoded input item: a key, an SGR mouse report, a bracketed
// paste, or a focus change.
type Report struct {
	Kind    ReportKind
	Key     Key
	Mouse   Mouse
	Text    string
	Focused bool
}

// ReportKind discriminates a Report.
type ReportKind uint8

const (
	ReportKey ReportKind = iota + 1
	ReportMouse
	ReportPaste
	ReportFocus
)

func (m Mouse) String() string {
	return strconv.Itoa(m.X) + "," + strconv.Itoa(m.Y)
}
