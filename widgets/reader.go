package widgets

import (
	"strings"
	"unicode"

	"github.com/IMetZach/daifuku"
)

// ReaderOptions configures a Reader. Lines wrap unless NoWrap is set, in
// which case the view scrolls horizontally. A zero Style selects the
// widget default: plain text and a reversed cursor cell.
//
// PassKeys lists keys that Offer leaves unconsumed so a host can handle
// them. An empty list keeps the usual editing keys, including Ctrl-K
// kill-to-end.
type ReaderOptions struct {
	NoWrap   bool
	Text     daifuku.Style
	Cursor   daifuku.Style
	PassKeys []daifuku.Key
}

// Reader is a multi-line text field.
//
// Printable keys and PasteEvent insert. Enter splits a line. Arrows, Home,
// End, Page Up, and Page Down move. Ctrl-A and Ctrl-E jump within the line,
// Ctrl-Left and Ctrl-Right (and Alt-b, Alt-f) move by words, and Ctrl-K,
// Ctrl-U, and Ctrl-W delete to the end, to the start, and the previous word.
// PassKeys leaves listed keys unconsumed so a host can handle them; the
// default still treats Ctrl-K as kill-to-end.
// Backspace and Delete remove one character and join lines at the edges.
// A click moves the cursor when mouse tracking is on. Draw also parks the
// hardware cursor on the screen.
type Reader struct {
	plane *daifuku.Plane
	opts  ReaderOptions
	lines [][]rune
	line  int
	col   int
	top   int
	left  int
	pref  int
}

type readerRow struct {
	line  int
	start int
	end   int
}

// NewReader builds an empty reader on plane. The plane is not closed.
func NewReader(plane *daifuku.Plane, opts ReaderOptions) (*Reader, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	r := &Reader{
		plane: plane,
		opts:  opts,
		lines: [][]rune{{}},
		pref:  -1,
	}
	r.opts.Cursor = defaultStyle(opts.Cursor, daifuku.Style{}.WithAttr(daifuku.Reverse))
	r.opts.PassKeys = append([]daifuku.Key(nil), opts.PassKeys...)
	return r, nil
}

// Plane is the plane the reader draws on.
func (r *Reader) Plane() *daifuku.Plane {
	if r == nil {
		return nil
	}
	return r.plane
}

// Close is a no-op. The caller's plane stays open.
func (r *Reader) Close() {}

// Text is the buffer with '\n' between lines.
func (r *Reader) Text() string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	for i, line := range r.lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(string(line))
	}
	return b.String()
}

// Write inserts s at the cursor. '\n' and '\r\n' split lines. Tabs expand
// to four spaces.
func (r *Reader) Write(s string) {
	if r == nil {
		return
	}
	r.insert(s)
}

// Clear deletes the buffer and parks the cursor at the start.
func (r *Reader) Clear() {
	if r == nil {
		return
	}
	r.lines = [][]rune{{}}
	r.line = 0
	r.col = 0
	r.top = 0
	r.left = 0
	r.pref = -1
}

// Offer handles editing keys, paste, and clicks when mouse tracking is on.
func (r *Reader) Offer(ev daifuku.Event) bool {
	if r == nil {
		return false
	}
	switch e := ev.(type) {
	case daifuku.KeyEvent:
		return r.offerKey(e.Key)
	case daifuku.PasteEvent:
		r.insert(e.Text)
		return true
	case daifuku.MouseEvent:
		if !mouseEnabled(r.plane) {
			return false
		}
		return r.offerMouse(e)
	default:
		return false
	}
}

func (r *Reader) offerKey(k daifuku.Key) bool {
	if passKey(r.opts.PassKeys, k) {
		return false
	}
	if k.IsCtrl('a') {
		r.col = 0
		r.pref = 0
		return true
	}
	if k.IsCtrl('e') {
		r.col = len(r.curLine())
		r.pref = -1
		return true
	}
	if k.IsCtrl('k') {
		r.killEnd()
		return true
	}
	if k.IsCtrl('u') {
		r.killStart()
		return true
	}
	if k.IsCtrl('w') {
		r.killWord()
		return true
	}
	switch k.Code {
	case daifuku.KeyLeft:
		if k.Mod&daifuku.ModCtrl != 0 {
			r.wordLeft()
		} else {
			r.horizontal(-1)
		}
		return true
	case daifuku.KeyRight:
		if k.Mod&daifuku.ModCtrl != 0 {
			r.wordRight()
		} else {
			r.horizontal(1)
		}
		return true
	case daifuku.KeyUp:
		r.vertical(-1)
		return true
	case daifuku.KeyDown:
		r.vertical(1)
		return true
	case daifuku.KeyPgUp:
		r.vertical(-r.viewHeight())
		return true
	case daifuku.KeyPgDown:
		r.vertical(r.viewHeight())
		return true
	case daifuku.KeyHome:
		if k.Mod&daifuku.ModCtrl != 0 {
			r.line = 0
			r.col = 0
		} else {
			r.col = 0
		}
		r.pref = 0
		return true
	case daifuku.KeyEnd:
		if k.Mod&daifuku.ModCtrl != 0 {
			r.line = len(r.lines) - 1
		}
		r.col = len(r.curLine())
		r.pref = -1
		return true
	case daifuku.KeyBackspace:
		r.backspace()
		return true
	case daifuku.KeyDelete:
		r.delete()
		return true
	case daifuku.KeyEnter:
		r.splitLine()
		return true
	case daifuku.KeyTab:
		r.insert("    ")
		return true
	case daifuku.KeyRune:
		if k.Mod&daifuku.ModCtrl != 0 {
			return false
		}
		if k.Mod&daifuku.ModAlt != 0 {
			switch unicode.ToLower(k.Rune) {
			case 'b':
				r.wordLeft()
				return true
			case 'f':
				r.wordRight()
				return true
			default:
				return false
			}
		}
		if k.Rune < 0x20 {
			return false
		}
		r.insertRune(k.Rune)
		return true
	default:
		return false
	}
}

func (r *Reader) offerMouse(me daifuku.MouseEvent) bool {
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return false
	}
	x, y, inside := local(r.plane, me.X, me.Y)
	if !inside {
		return false
	}
	r.place(x, y)
	return true
}

func (r *Reader) insert(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	for _, ch := range s {
		switch ch {
		case '\n':
			r.splitLine()
		case '\t':
			for i := 0; i < 4; i++ {
				r.insertRune(' ')
			}
		default:
			if ch < 0x20 {
				continue
			}
			r.insertRune(ch)
		}
	}
}

func (r *Reader) insertRune(ch rune) {
	r.clampCursor()
	line := r.curLine()
	next := make([]rune, len(line)+1)
	copy(next, line[:r.col])
	next[r.col] = ch
	copy(next[r.col+1:], line[r.col:])
	r.lines[r.line] = next
	r.col++
	r.pref = -1
}

func (r *Reader) splitLine() {
	r.clampCursor()
	line := r.curLine()
	rest := append([]rune(nil), line[r.col:]...)
	r.lines[r.line] = append([]rune(nil), line[:r.col]...)
	r.lines = append(r.lines, nil)
	copy(r.lines[r.line+2:], r.lines[r.line+1:])
	r.lines[r.line+1] = rest
	r.line++
	r.col = 0
	r.pref = 0
}

func (r *Reader) backspace() {
	r.clampCursor()
	if r.col > 0 {
		line := r.curLine()
		r.col--
		r.lines[r.line] = append(line[:r.col], line[r.col+1:]...)
		r.pref = -1
		return
	}
	if r.line == 0 {
		return
	}
	prev := r.lines[r.line-1]
	r.col = len(prev)
	r.lines[r.line-1] = append(prev, r.lines[r.line]...)
	r.lines = append(r.lines[:r.line], r.lines[r.line+1:]...)
	r.line--
	r.pref = -1
}

func (r *Reader) delete() {
	r.clampCursor()
	line := r.curLine()
	if r.col < len(line) {
		r.lines[r.line] = append(line[:r.col], line[r.col+1:]...)
		r.pref = -1
		return
	}
	if r.line+1 >= len(r.lines) {
		return
	}
	r.lines[r.line] = append(line, r.lines[r.line+1]...)
	r.lines = append(r.lines[:r.line+1], r.lines[r.line+2:]...)
}

func (r *Reader) killEnd() {
	r.clampCursor()
	line := r.curLine()
	if r.col < len(line) {
		r.lines[r.line] = append([]rune(nil), line[:r.col]...)
		return
	}
	if r.line+1 < len(r.lines) {
		r.lines[r.line] = append(line, r.lines[r.line+1]...)
		r.lines = append(r.lines[:r.line+1], r.lines[r.line+2:]...)
	}
}

func (r *Reader) killStart() {
	r.clampCursor()
	line := r.curLine()
	r.lines[r.line] = append([]rune(nil), line[r.col:]...)
	r.col = 0
	r.pref = 0
}

func (r *Reader) killWord() {
	r.clampCursor()
	if r.col == 0 {
		r.backspace()
		return
	}
	to := wordLeftIndex(r.curLine(), r.col)
	line := r.curLine()
	r.lines[r.line] = append(append([]rune(nil), line[:to]...), line[r.col:]...)
	r.col = to
	r.pref = -1
}

func (r *Reader) horizontal(delta int) {
	r.clampCursor()
	r.pref = -1
	if delta < 0 {
		if r.col > 0 {
			r.col--
			return
		}
		if r.line > 0 {
			r.line--
			r.col = len(r.lines[r.line])
		}
		return
	}
	if r.col < len(r.curLine()) {
		r.col++
		return
	}
	if r.line+1 < len(r.lines) {
		r.line++
		r.col = 0
	}
}

func (r *Reader) vertical(delta int) {
	rows := r.layout(r.viewWidth())
	ri, col := r.cursorAt(rows)
	if r.pref < 0 {
		r.pref = col
	}
	ri = clamp(ri+delta, 0, len(rows)-1)
	row := rows[ri]
	r.line = row.line
	r.col = hitRune(r.lines[row.line], row.start, row.end, r.pref)
}

func (r *Reader) wordLeft() {
	r.clampCursor()
	r.pref = -1
	if r.col == 0 && r.line > 0 {
		r.line--
		r.col = len(r.lines[r.line])
		return
	}
	r.col = wordLeftIndex(r.curLine(), r.col)
}

func (r *Reader) wordRight() {
	r.clampCursor()
	r.pref = -1
	line := r.curLine()
	if r.col >= len(line) && r.line+1 < len(r.lines) {
		r.line++
		r.col = 0
		return
	}
	col := r.col
	for col < len(line) && !unicode.IsSpace(line[col]) {
		col++
	}
	for col < len(line) && unicode.IsSpace(line[col]) {
		col++
	}
	r.col = col
}

func (r *Reader) place(x, y int) {
	rows := r.layout(r.viewWidth())
	ri := r.top + y
	if ri < 0 {
		ri = 0
	}
	if ri >= len(rows) {
		ri = len(rows) - 1
	}
	row := rows[ri]
	r.line = row.line
	r.col = hitRune(r.lines[row.line], row.start, row.end, r.left+x)
	r.pref = r.left + x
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

func hitRune(line []rune, start, end, x int) int {
	if start < 0 {
		start = 0
	}
	if end > len(line) {
		end = len(line)
	}
	if end < start {
		end = start
	}
	cols := 0
	for i := start; i < end; i++ {
		w := runeWidth(line[i])
		if w < 1 {
			w = 1
		}
		if x < cols+w {
			return i
		}
		cols += w
	}
	return end
}

func (r *Reader) curLine() []rune {
	r.clampCursor()
	return r.lines[r.line]
}

func (r *Reader) clampCursor() {
	if len(r.lines) == 0 {
		r.lines = [][]rune{{}}
	}
	if r.line < 0 {
		r.line = 0
	}
	if r.line >= len(r.lines) {
		r.line = len(r.lines) - 1
	}
	if r.lines[r.line] == nil {
		r.lines[r.line] = []rune{}
	}
	if r.col < 0 {
		r.col = 0
	}
	if r.col > len(r.lines[r.line]) {
		r.col = len(r.lines[r.line])
	}
}

func (r *Reader) viewWidth() int {
	if r == nil || r.plane == nil {
		return 1
	}
	w, _ := r.plane.Size()
	if w < 1 {
		return 1
	}
	return w
}

func (r *Reader) viewHeight() int {
	if r == nil || r.plane == nil {
		return 1
	}
	_, h := r.plane.Size()
	if h < 1 {
		return 1
	}
	return h
}

func (r *Reader) layout(width int) []readerRow {
	if width < 1 {
		width = 1
	}
	var rows []readerRow
	for li, line := range r.lines {
		if r.opts.NoWrap || len(line) == 0 {
			rows = append(rows, readerRow{line: li, start: 0, end: len(line)})
			continue
		}
		start := 0
		cols := 0
		for i, ch := range line {
			cw := runeWidth(ch)
			if cw < 1 {
				cw = 1
			}
			if cols > 0 && cols+cw > width {
				rows = append(rows, readerRow{line: li, start: start, end: i})
				start = i
				cols = 0
			}
			cols += cw
		}
		rows = append(rows, readerRow{line: li, start: start, end: len(line)})
	}
	if len(rows) == 0 {
		rows = []readerRow{{}}
	}
	return rows
}

func (r *Reader) cursorAt(rows []readerRow) (int, int) {
	for i, row := range rows {
		if row.line != r.line {
			continue
		}
		next := i+1 < len(rows) && rows[i+1].line == r.line
		if r.col < row.end || !next {
			col := r.col
			if col < row.start {
				col = row.start
			}
			if col > row.end {
				col = row.end
			}
			return i, runesWidth(r.lines[r.line][row.start:col])
		}
	}
	if len(rows) == 0 {
		return 0, 0
	}
	return len(rows) - 1, 0
}

// Draw paints the visible lines and parks the hardware cursor.
func (r *Reader) Draw() {
	if r == nil || r.plane == nil {
		return
	}
	r.clampCursor()
	vw, vh := r.viewWidth(), r.viewHeight()
	rows := r.layout(vw)
	ri, cc := r.cursorAt(rows)
	if ri < r.top {
		r.top = ri
	}
	if ri >= r.top+vh {
		r.top = ri - vh + 1
	}
	if r.top < 0 {
		r.top = 0
	}
	maxTop := len(rows) - vh
	if maxTop < 0 {
		maxTop = 0
	}
	if r.top > maxTop {
		r.top = maxTop
	}
	if r.opts.NoWrap {
		if cc < r.left {
			r.left = cc
		}
		if cc >= r.left+vw {
			r.left = cc - vw + 1
		}
		if r.left < 0 {
			r.left = 0
		}
	} else {
		r.left = 0
	}
	fillRect(r.plane, 0, 0, vw, vh, r.opts.Text)
	var cursorX, cursorY int
	cursorOn := false
	for i := 0; i < vh && r.top+i < len(rows); i++ {
		row := rows[r.top+i]
		line := r.lines[row.line]
		col := 0
		for n := row.start; n < row.end && n < len(line); n++ {
			cw := runeWidth(line[n])
			if cw < 1 {
				cw = 1
			}
			if col+cw <= r.left {
				col += cw
				continue
			}
			sx := col - r.left
			if sx >= vw || sx+cw > vw {
				break
			}
			st := r.opts.Text
			if r.top+i == ri && r.col == n {
				st = r.opts.Cursor
				cursorX, cursorY, cursorOn = sx, i, true
			}
			r.plane.SetCell(sx, i, line[n], st)
			col += cw
		}
		if r.top+i == ri && r.col >= row.end {
			sx := col - r.left
			if sx >= 0 && sx < vw {
				r.plane.SetCell(sx, i, ' ', r.opts.Cursor)
				cursorX, cursorY, cursorOn = sx, i, true
			}
		}
	}
	if scr := r.plane.Screen(); scr != nil && cursorOn {
		ox, oy := origin(r.plane)
		scr.SetCursor(ox+cursorX, oy+cursorY)
	}
}
