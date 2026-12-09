package cell

import (
	"io"
	"strings"
	"unicode/utf8"

	"github.com/IMetZach/daifuku/internal/caps"
	"github.com/IMetZach/daifuku/internal/width"
)

// Display is the front buffer the program draws into and the back buffer
// of what was last successfully flushed. It is not safe for concurrent use;
// daifuku.Screen serializes access.
//
// Flush assumes the physical cursor starts at the origin with a default pen,
// which is the state left by the alternate-screen enter sequence. It tracks
// both across flushes so unchanged cells and an unchanged pen emit nothing.
type Display struct {
	front, back *buffer
	seq         caps.Set
	render      Render
	curX, curY  int
	curKnown    bool
	pen         Style
	penKnown    bool
	invalidate  bool
	// graphemes selects Unicode grapheme clusters in SetString. NewDisplay
	// starts with this on. Off measures each code point.
	graphemes bool
}

// NewDisplay returns a display of the given size in cells. Non-positive
// dimensions are raised to 1. The grid is blank and the cursor is assumed
// to be at the origin with a default pen.
func NewDisplay(w, h int) *Display {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return &Display{
		front:     newBuffer(w, h),
		back:      newBuffer(w, h),
		seq:       caps.XTerm(),
		render:    defaultRender(),
		curKnown:  true,
		penKnown:  true,
		graphemes: true,
	}
}

// SetGraphemeClustering selects how SetString measures text. True keeps
// each grapheme cluster on one cell. False measures each code point, which
// matches a terminal that does not cluster ZWJ sequences.
func (d *Display) SetGraphemeClustering(on bool) {
	if d == nil {
		return
	}
	d.graphemes = on
}

// Size returns the grid width and height.
func (d *Display) Size() (width, height int) {
	return d.front.w, d.front.h
}

// Present replaces the front buffer with cells. len(cells) must equal
// width*height, in row-major order, and wide clusters must already be
// intact. Flush still diffs this buffer against the last frame.
func (d *Display) Present(cells []Cell) {
	if d == nil || d.front == nil || len(cells) != len(d.front.cells) {
		return
	}
	copy(d.front.cells, cells)
}

// Cursor reports the cursor position the diff believes is on screen.
// known is false after a write in the last column, until an absolute move.
func (d *Display) Cursor() (x, y int, known bool) {
	if d == nil {
		return 0, 0, false
	}
	return d.curX, d.curY, d.curKnown
}

// ForgetCursor marks the hardware cursor unknown. The next flush uses an
// absolute move. Graphics sequences that park the cursor (Sixel, iTerm2,
// a Kitty placement) call this so the diff does not assume the old cell.
func (d *Display) ForgetCursor() {
	if d == nil {
		return
	}
	d.curKnown = false
}

// Invalidate forces the next Flush to clear the physical screen before
// drawing. A Sixel or iTerm2 image has no delete command; clearing is
// how a move or a removal leaves the old pixels behind.
func (d *Display) Invalidate() {
	if d == nil {
		return
	}
	d.invalidate = true
}

// PlaceExact writes cluster at x, y as one cell and emits its foreground
// without quantizing it. width is forced to 1: Kitty's placeholder
// U+10EEEE is one cell on that terminal and two columns in the Unicode
// width tables.
func (d *Display) PlaceExact(x, y int, cluster string, fg Color) {
	if d == nil || cluster == "" {
		return
	}
	d.place(x, y, cluster, 1, Style{FG: fg, exact: true})
}

// NoteCursor records a cursor move made outside the diff, so the next
// Flush does not repeat a relative jump from the old position.
func (d *Display) NoteCursor(x, y int) {
	if d == nil {
		return
	}
	d.curX, d.curY = x, y
	d.curKnown = true
}

// Clear blanks the front buffer. The terminal changes on the next Flush.
func (d *Display) Clear() {
	d.front.clear()
}

// SetCell stores r at x, y. Coordinates are zero-based; the origin is the
// top left. Out-of-range cells and zero-width scalars are ignored. A wide
// rune occupies Width columns and must fit on the rest of the row; the
// cells after the first are continuations.
func (d *Display) SetCell(x, y int, r rune, st Style) {
	if r == utf8.RuneError {
		return
	}
	d.place(x, y, string(r), width.Rune(r), st)
}

// SetString writes text at x, y in a single row. It does not wrap. With
// grapheme clustering, combining marks, variation selectors, and ZWJ
// sequences stay on one cell. Without it, each code point is measured on
// its own and a zero-width scalar stays attached to the previous cell.
// Text that would pass the right edge is clipped. An out-of-range row is
// ignored.
func (d *Display) SetString(x, y int, text string, st Style) {
	if y < 0 || y >= d.front.h {
		return
	}
	for _, g := range width.Segments(text, d.graphemes) {
		if g.Width < 1 {
			continue
		}
		if x >= d.front.w || x+g.Width > d.front.w {
			return
		}
		d.place(x, y, g.Text, g.Width, st)
		x += g.Width
	}
}

// place writes a grapheme and its continuation cells, clearing any wide
// cluster those columns previously belonged to.
func (d *Display) place(x, y int, cluster string, w int, st Style) {
	if x < 0 || y < 0 || y >= d.front.h || x >= d.front.w || w < 1 || x+w > d.front.w {
		return
	}
	for i := 0; i < w; i++ {
		d.clearWide(x+i, y)
	}
	r, _ := utf8.DecodeRuneInString(cluster)
	d.front.set(x, y, Cell{
		Cluster:   cluster,
		Rune:      r,
		Attr:      st.Attr,
		Underline: st.Underline,
		FG:        st.FG,
		BG:        st.BG,
		Width:     w,
		exact:     st.exact,
	})
	for i := 1; i < w; i++ {
		d.front.set(x+i, y, Cell{Width: 0})
	}
}

// clearWide blanks a wide cluster that covers x, whether x is the primary
// cell or one of its continuations.
func (d *Display) clearWide(x, y int) {
	start := x
	c := d.front.at(x, y)
	if c.Width == 0 {
		for i := x - 1; i >= 0; i-- {
			p := d.front.at(i, y)
			if p.Width > 1 && i+p.Width > x {
				start = i
				c = p
				break
			}
			if p.Width != 0 {
				return
			}
		}
	}
	if c.Width <= 1 {
		return
	}
	end := start + c.Width
	if end > d.front.w {
		end = d.front.w
	}
	for i := start; i < end; i++ {
		d.front.set(i, y, blankCell())
	}
}

// SetRender selects color depth, direct-color syntax, and bce behavior.
func (d *Display) SetRender(r Render) {
	d.render = r
}

// Resize changes the grid. Overlapping front-buffer content is kept. The
// back buffer is discarded and the next Flush clears the physical screen,
// because emulator reflow on SIGWINCH is not something we can diff against.
// A no-op size returns false.
func (d *Display) Resize(w, h int) bool {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if d.front.w == w && d.front.h == h {
		return false
	}
	d.front = d.front.resized(w, h)
	d.back = newBuffer(w, h)
	d.invalidate = true
	d.curKnown = false
	d.penKnown = false
	return true
}

// Flush writes the smallest update that makes the terminal match the front
// buffer. A nil error means the back buffer now matches the front. On error
// the next successful Flush clears the screen and redraws, so a short write
// cannot leave the diff permanently wrong.
func (d *Display) Flush(w io.Writer) error {
	curX, curY := d.curX, d.curY
	curKnown := d.curKnown
	pen := d.pen
	penKnown := d.penKnown
	next := d.back.clone()

	var b strings.Builder
	if d.invalidate {
		b.WriteString(d.seq.FullClear())
		curX, curY = 0, 0
		curKnown = true
		pen = Style{}
		penKnown = true
		next.clear()
	}

	width, height := d.front.w, d.front.h
	for y := 0; y < height; y++ {
		for x := 0; x < width; {
			cur := d.front.at(x, y)
			if cur.Width == 0 {
				// Continuation of a wide cluster. The primary cell emits
				// the grapheme and accounts for these columns.
				next.set(x, y, cur)
				x++
				continue
			}
			if cur == next.at(x, y) {
				x++
				continue
			}
			if d.render.BCE && isBlank(cur) && blankRest(d.front, x, y) && penBGDefault(pen, penKnown) {
				b.WriteString(moveTo(curKnown, curX, curY, x, y))
				b.WriteString(d.seq.EraseLine)
				for i := x; i < width; i++ {
					next.set(i, y, d.front.at(i, y))
				}
				curX, curY = x, y
				curKnown = true
				break
			}
			b.WriteString(moveTo(curKnown, curX, curY, x, y))
			st := cur.style()
			if !penKnown || st != pen {
				b.WriteString(sgrFor(st, d.render))
				pen = st
				penKnown = true
			}
			text := cur.Cluster
			if text == "" {
				r := cur.Rune
				if r == 0 {
					r = ' '
				}
				text = string(r)
			}
			b.WriteString(text)
			next.set(x, y, cur)
			adv := cur.Width
			if adv < 1 {
				adv = 1
			}
			for i := 1; i < adv && x+i < width; i++ {
				next.set(x+i, y, d.front.at(x+i, y))
			}
			if x+adv >= width {
				// Writing the last column arms xterm's pending wrap. The
				// cursor position is no longer reliable until an absolute
				// move. CUP also cancels the pending wrap, which keeps the
				// bottom-right cell from scrolling the screen.
				curKnown = false
			} else {
				curX = x + adv
				curY = y
				curKnown = true
			}
			x += adv
		}
	}

	if b.Len() == 0 {
		return nil
	}
	if err := writeAll(w, b.String()); err != nil {
		d.invalidate = true
		return err
	}
	d.back = next
	d.curX, d.curY = curX, curY
	d.curKnown = curKnown
	d.pen = pen
	d.penKnown = penKnown
	d.invalidate = false
	return nil
}

func penBGDefault(pen Style, known bool) bool {
	return !known || pen.BG.Kind == ColorDefault
}

func writeAll(w io.Writer, s string) error {
	buf := []byte(s)
	for len(buf) > 0 {
		n, err := w.Write(buf)
		if n > 0 {
			buf = buf[n:]
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

// moveTo returns the shortest single jump from the tracked cursor to x, y.
// Ties keep CUP, which is absolute and always correct. An unknown cursor
// is always CUP. Carriage return is used when it is shorter; raw mode has
// disabled OPOST, but the emulator still honors CR as "column 0".
func moveTo(known bool, fromX, fromY, toX, toY int) string {
	cup := caps.CUP(toY+1, toX+1)
	if !known {
		return cup
	}
	if fromX == toX && fromY == toY {
		return ""
	}
	best := cup
	consider := func(seq string) {
		if seq != "" && len(seq) < len(best) {
			best = seq
		}
	}
	if fromY == toY {
		if toX > fromX {
			consider(caps.CUF(toX - fromX))
		} else if toX < fromX {
			consider(caps.CUB(fromX - toX))
		}
		if toX == 0 && fromX != 0 {
			consider("\r")
		}
	}
	if fromX == toX {
		if toY > fromY {
			consider(caps.CUD(toY - fromY))
		} else if toY < fromY {
			consider(caps.CUU(fromY - toY))
		}
	}
	if toX == 0 && fromX != 0 && toY != fromY {
		var b strings.Builder
		b.WriteByte('\r')
		if toY > fromY {
			b.WriteString(caps.CUD(toY - fromY))
		} else {
			b.WriteString(caps.CUU(fromY - toY))
		}
		consider(b.String())
	}
	return best
}
