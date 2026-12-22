package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/IMetZach/daifuku"
)

// Span is a run of text in one style. A zero Style uses the viewport Style.
type Span struct {
	Text  string
	Style daifuku.Style
}

// ViewportOptions configures a Viewport. A zero Style selects the widget
// default: terminal default text and a dim scrollbar. Wrap breaks long
// lines. Follow pins the view to the newest line until the user scrolls.
// MaxLines of 0 keeps every line. Scrollbars draws a track when content
// overflows.
type ViewportOptions struct {
	Scrollbars     bool
	Wrap           bool
	Follow         bool
	MaxLines       int
	Style          daifuku.Style
	ScrollbarStyle daifuku.Style
}

// Viewport is a scrolling text view on a plane the caller owns.
//
// SetLines, AppendLine, Append, and Write replace or extend the buffer.
// Draw paints the visible window and never calls NewPlane. Offer scrolls
// with arrows, j/k/h/l, Page Up, Page Down, Home, End, g, and G.
// Horizontal arrows and Shift-Left or Shift-Right pan when Wrap is off.
// The wheel scrolls only when the screen was opened with WithMouse.
type Viewport struct {
	plane    *daifuku.Plane
	opts     ViewportOptions
	lines    [][]Span
	partial  []Span
	offX     int
	offY     int
	follow   bool
	contentW int
	contentH int
}

// NewViewport builds a viewport on plane. The plane is not closed.
func NewViewport(plane *daifuku.Plane, opts ViewportOptions) (*Viewport, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	v := &Viewport{plane: plane, opts: opts, follow: opts.Follow}
	v.opts.Style = defaultStyle(opts.Style, daifuku.Style{})
	v.opts.ScrollbarStyle = defaultStyle(opts.ScrollbarStyle, daifuku.Style{}.WithAttr(daifuku.Dim))
	if v.opts.MaxLines < 0 {
		v.opts.MaxLines = 0
	}
	return v, nil
}

// Plane is the plane the viewport draws on.
func (v *Viewport) Plane() *daifuku.Plane {
	if v == nil {
		return nil
	}
	return v.plane
}

// Offset is the current scroll origin in content cells.
func (v *Viewport) Offset() (x, y int) {
	if v == nil {
		return 0, 0
	}
	return v.offX, v.offY
}

// Follow reports whether new content still pins the view to the bottom.
func (v *Viewport) Follow() bool {
	return v != nil && v.follow
}

// SetFollow pins or releases the tail. Pinning jumps to the bottom.
func (v *Viewport) SetFollow(on bool) {
	if v == nil {
		return
	}
	v.follow = on
	if on {
		v.ScrollToBottom()
	}
}

// LineCount is the number of stored lines, including a trailing partial line.
func (v *Viewport) LineCount() int {
	if v == nil {
		return 0
	}
	n := len(v.lines)
	if len(v.partial) > 0 {
		n++
	}
	return n
}

// SetLines replaces the buffer with plain lines.
func (v *Viewport) SetLines(lines []string) {
	if v == nil {
		return
	}
	spans := make([][]Span, len(lines))
	for i, s := range lines {
		spans[i] = []Span{{Text: s, Style: v.opts.Style}}
	}
	v.SetSpans(spans)
}

// SetSpans replaces the buffer with styled lines.
func (v *Viewport) SetSpans(lines [][]Span) {
	if v == nil {
		return
	}
	v.lines = cloneLines(lines, v.opts.Style)
	v.partial = nil
	v.trim()
	v.afterContent()
}

// AppendLine adds one complete line.
func (v *Viewport) AppendLine(s string) {
	v.AppendSpans([]Span{{Text: s}})
}

// AppendSpans adds one complete styled line.
func (v *Viewport) AppendSpans(spans []Span) {
	if v == nil {
		return
	}
	if len(v.partial) > 0 {
		v.lines = append(v.lines, v.partial)
		v.partial = nil
	}
	v.lines = append(v.lines, cloneSpans(spans, v.opts.Style))
	v.trim()
	v.afterContent()
}

// Append adds text, splitting on newlines. A trailing fragment stays open
// until a newline or AppendLine finishes it.
func (v *Viewport) Append(s string) {
	if v == nil {
		return
	}
	v.ingest(s)
	v.trim()
	v.afterContent()
}

// Write implements io.Writer. Bytes are appended as UTF-8 text.
func (v *Viewport) Write(p []byte) (int, error) {
	if v == nil {
		return 0, ErrNilPlane
	}
	v.Append(string(p))
	return len(p), nil
}

// Clear drops every line and resets the scroll origin.
func (v *Viewport) Clear() {
	if v == nil {
		return
	}
	v.lines = nil
	v.partial = nil
	v.offX, v.offY = 0, 0
	v.follow = v.opts.Follow
}

// ScrollBy moves the origin by dx and dy cells, then clamps.
func (v *Viewport) ScrollBy(dx, dy int) {
	if v == nil {
		return
	}
	if dy != 0 {
		v.follow = false
	}
	v.offX += dx
	v.offY += dy
	v.clampScroll()
}

// ScrollTo sets the origin, then clamps.
func (v *Viewport) ScrollTo(x, y int) {
	if v == nil {
		return
	}
	v.follow = false
	v.offX, v.offY = x, y
	v.clampScroll()
}

// ScrollToBottom pins the origin to the last page. Follow resumes when
// the viewport was created with Follow.
func (v *Viewport) ScrollToBottom() {
	if v == nil {
		return
	}
	v.measure()
	_, vh := v.viewSize()
	v.offY = v.contentH - vh
	if v.offY < 0 {
		v.offY = 0
	}
	v.clampScroll()
	if v.opts.Follow {
		v.follow = true
	}
}

// Resize re-clamps the origin to the current plane size. Call it after
// the plane is resized, then Draw.
func (v *Viewport) Resize() {
	if v == nil {
		return
	}
	if v.follow {
		v.ScrollToBottom()
		return
	}
	v.clampScroll()
}

// Offer scrolls the view. Mouse events are ignored unless tracking is on.
func (v *Viewport) Offer(ev daifuku.Event) bool {
	if v == nil {
		return false
	}
	if key, ok := keyOf(ev); ok {
		return v.offerKey(key)
	}
	me, ok := ev.(daifuku.MouseEvent)
	if !ok || !mouseEnabled(v.plane) {
		return false
	}
	return v.offerMouse(me)
}

func (v *Viewport) offerKey(k daifuku.Key) bool {
	_, vh := v.viewSize()
	if vh < 1 {
		vh = 1
	}
	switch k.Code {
	case daifuku.KeyUp:
		v.ScrollBy(0, -1)
		return true
	case daifuku.KeyDown:
		v.ScrollBy(0, 1)
		return true
	case daifuku.KeyPgUp:
		v.ScrollBy(0, -vh)
		return true
	case daifuku.KeyPgDown:
		v.ScrollBy(0, vh)
		return true
	case daifuku.KeyHome:
		v.ScrollTo(0, 0)
		return true
	case daifuku.KeyEnd:
		v.offX = 0
		v.ScrollToBottom()
		return true
	case daifuku.KeyLeft:
		if v.opts.Wrap {
			return false
		}
		v.ScrollBy(-1, 0)
		return true
	case daifuku.KeyRight:
		if v.opts.Wrap {
			return false
		}
		v.ScrollBy(1, 0)
		return true
	case daifuku.KeyRune:
		if k.Mod&^daifuku.ModShift != 0 {
			return false
		}
		switch k.Rune {
		case 'k':
			v.ScrollBy(0, -1)
			return true
		case 'j':
			v.ScrollBy(0, 1)
			return true
		case 'h':
			if v.opts.Wrap {
				return false
			}
			v.ScrollBy(-1, 0)
			return true
		case 'l':
			if v.opts.Wrap {
				return false
			}
			v.ScrollBy(1, 0)
			return true
		case 'g':
			v.ScrollTo(0, 0)
			return true
		case 'G':
			v.offX = 0
			v.ScrollToBottom()
			return true
		default:
			return false
		}
	default:
		return false
	}
}

func (v *Viewport) offerMouse(me daifuku.MouseEvent) bool {
	if _, _, inside := local(v.plane, me.X, me.Y); !inside {
		return false
	}
	if me.Action != daifuku.MouseWheel {
		return false
	}
	switch me.Button {
	case daifuku.ButtonWheelUp:
		v.ScrollBy(0, -1)
		return true
	case daifuku.ButtonWheelDown:
		v.ScrollBy(0, 1)
		return true
	case daifuku.ButtonWheelLeft:
		if v.opts.Wrap {
			return false
		}
		v.ScrollBy(-1, 0)
		return true
	case daifuku.ButtonWheelRight:
		if v.opts.Wrap {
			return false
		}
		v.ScrollBy(1, 0)
		return true
	default:
		return false
	}
}

// Draw paints the visible window for the current plane size. The plane
// is cleared first so a shrink leaves no ghost cells.
func (v *Viewport) Draw() {
	if v == nil || v.plane == nil {
		return
	}
	w, h := v.plane.Size()
	v.plane.Clear()
	fillPlane(v.plane, v.opts.Style)
	if w < 1 || h < 1 {
		return
	}
	if v.follow {
		v.ScrollToBottom()
	} else {
		v.clampScroll()
	}
	vw, vh := v.viewSize()
	rows := v.visualRows(vw)
	for y := 0; y < vh; y++ {
		idx := v.offY + y
		if idx >= len(rows) {
			break
		}
		v.drawRow(0, y, vw, rows[idx])
	}
	if v.opts.Scrollbars {
		v.drawScrollbars(w, h, vw, vh, len(rows))
	}
}

func (v *Viewport) ingest(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	for {
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			if s != "" {
				v.partial = appendSpan(v.partial, Span{Text: s, Style: v.opts.Style})
			}
			return
		}
		chunk := s[:i]
		line := v.partial
		if chunk != "" {
			line = appendSpan(line, Span{Text: chunk, Style: v.opts.Style})
		}
		v.lines = append(v.lines, line)
		v.partial = nil
		s = s[i+1:]
	}
}

func (v *Viewport) afterContent() {
	if v.follow {
		v.ScrollToBottom()
		return
	}
	v.clampScroll()
}

func (v *Viewport) trim() {
	if v.opts.MaxLines < 1 {
		return
	}
	n := len(v.lines)
	extra := 0
	if len(v.partial) > 0 {
		extra = 1
	}
	total := n + extra
	if total <= v.opts.MaxLines {
		return
	}
	drop := total - v.opts.MaxLines
	if drop > len(v.lines) {
		drop = len(v.lines)
	}
	v.lines = append([][]Span(nil), v.lines[drop:]...)
	v.offY -= drop
	if v.offY < 0 {
		v.offY = 0
	}
}

func (v *Viewport) viewSize() (int, int) {
	if v.plane == nil {
		return 0, 0
	}
	w, h := v.plane.Size()
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	v.measureAt(w)
	if !v.opts.Scrollbars {
		return w, h
	}
	needV := v.contentH > h
	needH := !v.opts.Wrap && v.contentW > w
	vw, vh := w, h
	if needV && vw > 0 {
		vw--
	}
	if needH && vh > 0 {
		vh--
	}
	v.measureAt(vw)
	needV = v.contentH > vh
	needH = !v.opts.Wrap && v.contentW > vw
	vw, vh = w, h
	if needV && vw > 0 {
		vw--
	}
	if needH && vh > 0 {
		vh--
	}
	v.measureAt(vw)
	return vw, vh
}

func (v *Viewport) measure() {
	w := 0
	if v.plane != nil {
		w, _ = v.plane.Size()
	}
	v.measureAt(w)
}

func (v *Viewport) measureAt(vw int) {
	rows := v.visualRows(vw)
	v.contentH = len(rows)
	v.contentW = 0
	for _, row := range rows {
		n := spansWidth(row, v.width)
		if n > v.contentW {
			v.contentW = n
		}
	}
}

func (v *Viewport) clampScroll() {
	v.measure()
	vw, vh := v.viewSize()
	maxX := 0
	if !v.opts.Wrap {
		maxX = v.contentW - vw
	}
	if maxX < 0 {
		maxX = 0
	}
	maxY := v.contentH - vh
	if maxY < 0 {
		maxY = 0
	}
	v.offX = clamp(v.offX, 0, maxX)
	v.offY = clamp(v.offY, 0, maxY)
}

func (v *Viewport) visualRows(vw int) [][]Span {
	src := v.allLines()
	if !v.opts.Wrap || vw < 1 {
		return src
	}
	var out [][]Span
	for _, line := range src {
		out = append(out, wrapSpans(line, vw, v.width)...)
	}
	return out
}

func (v *Viewport) allLines() [][]Span {
	if len(v.partial) == 0 {
		return v.lines
	}
	out := make([][]Span, 0, len(v.lines)+1)
	out = append(out, v.lines...)
	out = append(out, v.partial)
	return out
}

func (v *Viewport) width(s string) int {
	if v.plane != nil && v.plane.Screen() != nil {
		return v.plane.Screen().StringWidth(s)
	}
	return daifuku.StringWidth(s)
}

func (v *Viewport) drawRow(x, y, vw int, spans []Span) {
	col := -v.offX
	for _, sp := range spans {
		st := sp.Style
		if st == (daifuku.Style{}) {
			st = v.opts.Style
		}
		text := sp.Text
		for text != "" && col < vw {
			g, rest, gw := nextGlyph(text, v.width)
			if gw < 1 {
				text = rest
				continue
			}
			if col+gw <= 0 {
				col += gw
				text = rest
				continue
			}
			if col < 0 {
				col += gw
				text = rest
				continue
			}
			if col+gw > vw {
				break
			}
			put(v.plane, x+col, y, g, st)
			col += gw
			text = rest
		}
	}
}

func (v *Viewport) drawScrollbars(w, h, vw, vh, rows int) {
	st := v.opts.ScrollbarStyle
	if w > vw && h > 0 {
		trackH := h
		if h > vh {
			trackH = vh
		}
		thumbH, thumbY := thumb(trackH, rows, vh, v.offY)
		for y := 0; y < trackH; y++ {
			ch := '│'
			if y >= thumbY && y < thumbY+thumbH {
				ch = '█'
			}
			v.plane.SetCell(w-1, y, ch, st)
		}
	}
	if h > vh && w > 0 {
		trackW := w
		if w > vw {
			trackW = vw
		}
		thumbW, thumbX := thumb(trackW, v.contentW, vw, v.offX)
		for x := 0; x < trackW; x++ {
			ch := '─'
			if x >= thumbX && x < thumbX+thumbW {
				ch = '█'
			}
			v.plane.SetCell(x, h-1, ch, st)
		}
	}
}

func thumb(track, content, view, off int) (size, pos int) {
	if track < 1 {
		return 0, 0
	}
	if content <= view || content < 1 {
		return track, 0
	}
	size = track * view / content
	if size < 1 {
		size = 1
	}
	if size > track {
		size = track
	}
	maxOff := content - view
	if maxOff < 1 {
		return size, 0
	}
	pos = off * (track - size) / maxOff
	if pos < 0 {
		pos = 0
	}
	if pos+size > track {
		pos = track - size
	}
	return size, pos
}

func wrapSpans(spans []Span, cols int, width func(string) int) [][]Span {
	if cols < 1 {
		return [][]Span{spans}
	}
	var rows [][]Span
	var cur []Span
	used := 0
	flush := func() {
		rows = append(rows, cur)
		cur = nil
		used = 0
	}
	for _, sp := range spans {
		text := sp.Text
		for text != "" {
			g, rest, gw := nextGlyph(text, width)
			if gw < 1 {
				cur = appendSpan(cur, Span{Text: g, Style: sp.Style})
				text = rest
				continue
			}
			if used > 0 && used+gw > cols {
				flush()
			}
			cur = appendSpan(cur, Span{Text: g, Style: sp.Style})
			used += gw
			text = rest
			if used >= cols {
				flush()
			}
		}
	}
	if len(cur) > 0 || len(rows) == 0 {
		rows = append(rows, cur)
	}
	return rows
}

func nextGlyph(s string, width func(string) int) (g, rest string, w int) {
	if s == "" {
		return "", "", 0
	}
	_, n := utf8.DecodeRuneInString(s)
	if n < 1 {
		n = 1
	}
	// Keep combining marks with the previous base when they have no width.
	end := n
	for end < len(s) {
		r, m := utf8.DecodeRuneInString(s[end:])
		if m < 1 {
			break
		}
		if width(string(r)) > 0 {
			break
		}
		end += m
	}
	g = s[:end]
	return g, s[end:], width(g)
}

func spansWidth(spans []Span, width func(string) int) int {
	n := 0
	for _, sp := range spans {
		n += width(sp.Text)
	}
	return n
}

func cloneLines(lines [][]Span, fallback daifuku.Style) [][]Span {
	out := make([][]Span, len(lines))
	for i, line := range lines {
		out[i] = cloneSpans(line, fallback)
	}
	return out
}

func cloneSpans(spans []Span, fallback daifuku.Style) []Span {
	if len(spans) == 0 {
		return []Span{}
	}
	out := make([]Span, len(spans))
	for i, sp := range spans {
		if sp.Style == (daifuku.Style{}) {
			sp.Style = fallback
		}
		out[i] = sp
	}
	return out
}

func appendSpan(dst []Span, sp Span) []Span {
	if sp.Text == "" {
		return dst
	}
	if n := len(dst); n > 0 && dst[n-1].Style == sp.Style {
		dst[n-1].Text += sp.Text
		return dst
	}
	return append(dst, sp)
}
