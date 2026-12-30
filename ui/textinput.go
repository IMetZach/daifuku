package ui

import (
	"strings"
	"unicode"

	"github.com/IMetZach/daifuku"
)

// TextInputOptions configures a TextInput. A zero Style selects the
// widget default. Mask, when non-zero, draws that rune in place of each
// stored character. MaxLen of 0 is unlimited. Validate runs on Validate
// and on Form submit.
//
// PassKeys lists keys that Offer leaves unconsumed so a host can handle
// them. An empty list keeps the usual editing keys, including Ctrl-K
// kill-to-end.
type TextInputOptions struct {
	Placeholder      string
	Value            string
	Mask             rune
	MaxLen           int
	Validate         Validator
	Style            daifuku.Style
	FocusStyle       daifuku.Style
	PlaceholderStyle daifuku.Style
	ErrorStyle       daifuku.Style
	PassKeys         []daifuku.Key
}

// TextInput is a one-line editor on a plane the caller owns.
//
// Printable keys and PasteEvent insert. Left, Right, Home, End, Ctrl-A,
// and Ctrl-E move. Ctrl-Left, Ctrl-Right, Alt-b, and Alt-f move by words.
// Ctrl-K, Ctrl-U, and Ctrl-W delete to the end, to the start, and the
// previous word. PassKeys leaves listed keys unconsumed so a host can
// handle them; the default still treats Ctrl-K as kill-to-end.
// Backspace and Delete remove one character. The view
// scrolls horizontally so the cursor stays visible. A click places the
// cursor when mouse tracking is on. Enter and Tab are left for the
// caller. Draw parks the hardware cursor while focused.
type TextInput struct {
	plane   *daifuku.Plane
	opts    TextInputOptions
	value   []rune
	def     []rune
	col     int
	left    int
	focused bool
	err     string
}

// NewTextInput builds an input on plane. The plane is not closed.
func NewTextInput(plane *daifuku.Plane, opts TextInputOptions) (*TextInput, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	t := newTextInput(opts)
	t.plane = plane
	return t, nil
}

func newTextInput(opts TextInputOptions) *TextInput {
	t := &TextInput{opts: opts}
	t.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	t.opts.FocusStyle = defaultStyle(opts.FocusStyle, daifuku.Style{}.WithAttr(daifuku.Reverse))
	t.opts.PlaceholderStyle = defaultStyle(opts.PlaceholderStyle, daifuku.Style{}.WithAttr(daifuku.Dim))
	t.opts.ErrorStyle = defaultStyle(opts.ErrorStyle, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Red)))
	if t.opts.MaxLen < 0 {
		t.opts.MaxLen = 0
	}
	t.opts.PassKeys = append([]daifuku.Key(nil), opts.PassKeys...)
	t.SetValue(opts.Value)
	t.def = append([]rune(nil), t.value...)
	return t
}

// Bind attaches the input to plane. Form uses this for a child plane.
func (t *TextInput) Bind(plane *daifuku.Plane) error {
	if t == nil {
		return ErrNilPlane
	}
	if plane == nil {
		return ErrNilPlane
	}
	t.plane = plane
	return nil
}

// Plane is the plane the input draws on.
func (t *TextInput) Plane() *daifuku.Plane {
	if t == nil {
		return nil
	}
	return t.plane
}

// Value is the stored text. A mask does not change this string.
func (t *TextInput) Value() string {
	if t == nil {
		return ""
	}
	return string(t.value)
}

// SetValue replaces the buffer, clamps to MaxLen, and parks the cursor
// at the end.
func (t *TextInput) SetValue(s string) {
	if t == nil {
		return
	}
	t.value = t.clipRunes([]rune(s))
	t.col = len(t.value)
	t.left = 0
	t.err = ""
}

// Validate runs the configured validator and stores the error text.
func (t *TextInput) Validate() error {
	if t == nil {
		return nil
	}
	err := runValidate(t.opts.Validate, t.Value())
	if err != nil {
		t.err = err.Error()
		return err
	}
	t.err = ""
	return nil
}

// Error is the last validation message, or empty.
func (t *TextInput) Error() string {
	if t == nil {
		return ""
	}
	return t.err
}

// Reset restores the value from construction and clears the error.
func (t *TextInput) Reset() {
	if t == nil {
		return
	}
	t.value = append([]rune(nil), t.def...)
	t.col = len(t.value)
	t.left = 0
	t.err = ""
}

// SetFocused selects whether the input draws a cursor.
func (t *TextInput) SetFocused(focused bool) {
	if t != nil {
		t.focused = focused
	}
}

// Focused reports whether the input is drawing a cursor.
func (t *TextInput) Focused() bool {
	return t != nil && t.focused
}

// Offer handles editing keys, paste, and clicks when mouse tracking is on.
func (t *TextInput) Offer(ev daifuku.Event) bool {
	if t == nil {
		return false
	}
	switch e := ev.(type) {
	case daifuku.KeyEvent:
		return t.offerKey(e.Key)
	case daifuku.PasteEvent:
		t.insert(e.Text)
		return true
	case daifuku.MouseEvent:
		if !mouseEnabled(t.plane) {
			return false
		}
		return t.offerMouse(e)
	default:
		return false
	}
}

func (t *TextInput) offerKey(k daifuku.Key) bool {
	if passKey(t.opts.PassKeys, k) {
		return false
	}
	if k.IsCtrl('a') {
		t.col = 0
		return true
	}
	if k.IsCtrl('e') {
		t.col = len(t.value)
		return true
	}
	if k.IsCtrl('k') {
		t.killEnd()
		return true
	}
	if k.IsCtrl('u') {
		t.killStart()
		return true
	}
	if k.IsCtrl('w') {
		t.killWord()
		return true
	}
	switch k.Code {
	case daifuku.KeyLeft:
		if k.Mod&daifuku.ModCtrl != 0 {
			t.wordLeft()
		} else if t.col > 0 {
			t.col--
		}
		return true
	case daifuku.KeyRight:
		if k.Mod&daifuku.ModCtrl != 0 {
			t.wordRight()
		} else if t.col < len(t.value) {
			t.col++
		}
		return true
	case daifuku.KeyHome:
		t.col = 0
		return true
	case daifuku.KeyEnd:
		t.col = len(t.value)
		return true
	case daifuku.KeyBackspace:
		t.backspace()
		return true
	case daifuku.KeyDelete:
		t.delete()
		return true
	case daifuku.KeyRune:
		if k.Mod&daifuku.ModCtrl != 0 {
			return false
		}
		if k.Mod&daifuku.ModAlt != 0 {
			switch unicode.ToLower(k.Rune) {
			case 'b':
				t.wordLeft()
				return true
			case 'f':
				t.wordRight()
				return true
			default:
				return false
			}
		}
		if k.Rune < 0x20 {
			return false
		}
		t.insertRune(k.Rune)
		return true
	default:
		return false
	}
}

func (t *TextInput) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	x, y, inside := local(t.plane, me.X, me.Y)
	if !inside || y != 0 {
		return false
	}
	t.focused = true
	t.col = hitRune(t.displayRunes(), t.left+x)
	if t.col > len(t.value) {
		t.col = len(t.value)
	}
	return true
}

func (t *TextInput) insert(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	for _, ch := range s {
		switch ch {
		case '\n':
			continue
		case '\t':
			t.insertRune(' ')
		default:
			if ch < 0x20 {
				continue
			}
			t.insertRune(ch)
		}
	}
}

func (t *TextInput) insertRune(ch rune) {
	if t.opts.MaxLen > 0 && len(t.value) >= t.opts.MaxLen {
		return
	}
	t.clampCursor()
	next := make([]rune, len(t.value)+1)
	copy(next, t.value[:t.col])
	next[t.col] = ch
	copy(next[t.col+1:], t.value[t.col:])
	t.value = next
	t.col++
	t.err = ""
}

func (t *TextInput) backspace() {
	t.clampCursor()
	if t.col == 0 {
		return
	}
	t.col--
	t.value = append(t.value[:t.col], t.value[t.col+1:]...)
	t.err = ""
}

func (t *TextInput) delete() {
	t.clampCursor()
	if t.col >= len(t.value) {
		return
	}
	t.value = append(t.value[:t.col], t.value[t.col+1:]...)
	t.err = ""
}

func (t *TextInput) killEnd() {
	t.clampCursor()
	if t.col < len(t.value) {
		t.value = append([]rune(nil), t.value[:t.col]...)
		t.err = ""
	}
}

func (t *TextInput) killStart() {
	t.clampCursor()
	t.value = append([]rune(nil), t.value[t.col:]...)
	t.col = 0
	t.err = ""
}

func (t *TextInput) killWord() {
	t.clampCursor()
	if t.col == 0 {
		return
	}
	to := wordLeftIndex(t.value, t.col)
	t.value = append(append([]rune(nil), t.value[:to]...), t.value[t.col:]...)
	t.col = to
	t.err = ""
}

func (t *TextInput) wordLeft() {
	t.clampCursor()
	t.col = wordLeftIndex(t.value, t.col)
}

func (t *TextInput) wordRight() {
	t.clampCursor()
	col := t.col
	for col < len(t.value) && !unicode.IsSpace(t.value[col]) {
		col++
	}
	for col < len(t.value) && unicode.IsSpace(t.value[col]) {
		col++
	}
	t.col = col
}

func wordLeftIndex(line []rune, col int) int {
	if col > len(line) {
		col = len(line)
	}
	for col > 0 && unicode.IsSpace(line[col-1]) {
		col--
	}
	for col > 0 && !unicode.IsSpace(line[col-1]) {
		col--
	}
	return col
}

func (t *TextInput) clampCursor() {
	if t.col < 0 {
		t.col = 0
	}
	if t.col > len(t.value) {
		t.col = len(t.value)
	}
}

func (t *TextInput) clipRunes(rs []rune) []rune {
	var out []rune
	for _, ch := range rs {
		if ch == '\n' || ch == '\r' {
			continue
		}
		if ch < 0x20 && ch != '\t' {
			continue
		}
		if ch == '\t' {
			ch = ' '
		}
		out = append(out, ch)
		if t.opts.MaxLen > 0 && len(out) >= t.opts.MaxLen {
			break
		}
	}
	return out
}

func (t *TextInput) displayRunes() []rune {
	if t.opts.Mask == 0 {
		return t.value
	}
	out := make([]rune, len(t.value))
	for i := range out {
		out[i] = t.opts.Mask
	}
	return out
}

func (t *TextInput) viewWidth() int {
	if t == nil || t.plane == nil {
		return 1
	}
	w, _ := t.plane.Size()
	if w < 1 {
		return 1
	}
	return w
}

func (t *TextInput) cursorCol() int {
	return runesWidth(t.displayRunes()[:t.col])
}

// Draw paints the visible window of the value, or the placeholder.
func (t *TextInput) Draw() {
	if t == nil || t.plane == nil {
		return
	}
	t.clampCursor()
	vw := t.viewWidth()
	_, h := t.plane.Size()
	t.plane.Clear()
	st := t.opts.Style
	if t.err != "" {
		st = t.opts.ErrorStyle
	}
	fillPlane(t.plane, st)
	if h < 1 || vw < 1 {
		return
	}
	disp := t.displayRunes()
	cc := t.cursorCol()
	if cc < t.left {
		t.left = cc
	}
	if cc >= t.left+vw {
		t.left = cc - vw + 1
	}
	if t.left < 0 {
		t.left = 0
	}
	maxLeft := runesWidth(disp) - vw + 1
	if t.focused {
		if maxLeft < cc-vw+1 {
			maxLeft = cc - vw + 1
		}
	}
	if maxLeft < 0 {
		maxLeft = 0
	}
	if t.left > maxLeft && runesWidth(disp) > vw {
		t.left = maxLeft
	}
	if len(t.value) == 0 && t.opts.Placeholder != "" {
		put(t.plane, 0, 0, clip(t.opts.Placeholder, vw), t.opts.PlaceholderStyle)
		if t.focused {
			t.plane.SetCell(0, 0, firstRune(t.opts.Placeholder), t.opts.FocusStyle)
			t.parkCursor(0, 0)
		}
		return
	}
	col := 0
	cursorX := 0
	cursorOn := false
	for n, ch := range disp {
		cw := runeWidth(ch)
		if cw < 1 {
			cw = 1
		}
		if col+cw <= t.left {
			col += cw
			continue
		}
		sx := col - t.left
		if sx >= vw || sx+cw > vw {
			break
		}
		cst := st
		if t.focused && t.col == n {
			cst = t.opts.FocusStyle
			cursorX, cursorOn = sx, true
		}
		t.plane.SetCell(sx, 0, ch, cst)
		col += cw
	}
	if t.focused && t.col >= len(disp) {
		sx := col - t.left
		if sx >= 0 && sx < vw {
			t.plane.SetCell(sx, 0, ' ', t.opts.FocusStyle)
			cursorX, cursorOn = sx, true
		}
	}
	if cursorOn {
		t.parkCursor(cursorX, 0)
	}
}

func (t *TextInput) parkCursor(x, y int) {
	if !t.focused {
		return
	}
	scr := t.plane.Screen()
	if scr == nil {
		return
	}
	ox, oy := origin(t.plane)
	scr.SetCursor(ox+x, oy+y)
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return ' '
}
