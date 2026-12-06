package cell

import (
	"io"
	"strings"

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
	curX, curY  int
	curKnown    bool
	pen         Style
	penKnown    bool
	invalidate  bool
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
		front:    newBuffer(w, h),
		back:     newBuffer(w, h),
		seq:      caps.XTerm(),
		curKnown: true,
		penKnown: true,
	}
}

// Size returns the grid width and height.
func (d *Display) Size() (width, height int) {
	return d.front.w, d.front.h
}

// Clear blanks the front buffer. The terminal changes on the next Flush.
func (d *Display) Clear() {
	d.front.clear()
}

// SetCell stores r at x, y. Coordinates are zero-based; the origin is the
// top left. Out-of-range cells and non-printing runes are ignored. The rune
// must fit in the remaining columns.
func (d *Display) SetCell(x, y int, r rune, st Style) {
	if x < 0 || y < 0 || y >= d.front.h || x >= d.front.w {
		return
	}
	rw := width.Rune(r)
	if rw < 1 || x+rw > d.front.w {
		return
	}
	d.front.set(x, y, Cell{
		Rune:  r,
		Attr:  st.Attr,
		FG:    st.FG,
		BG:    st.BG,
		Width: rw,
	})
}

// SetString writes text at x, y in a single row. It does not wrap, and it
// does not interpret control characters; those runes are skipped. Text that
// would pass the right edge is clipped. An out-of-range row is ignored.
func (d *Display) SetString(x, y int, text string, st Style) {
	if x < 0 || y < 0 || y >= d.front.h {
		return
	}
	for _, r := range text {
		if x >= d.front.w {
			return
		}
		rw := width.Rune(r)
		if rw < 1 {
			continue
		}
		if x+rw > d.front.w {
			return
		}
		d.SetCell(x, y, r, st)
		x += rw
	}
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
			if cur == next.at(x, y) {
				x++
				continue
			}
			if isBlank(cur) && blankRest(d.front, x, y) {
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
				b.WriteString(sgrStyle(st))
				pen = st
				penKnown = true
			}
			r := cur.Rune
			if r == 0 {
				r = ' '
			}
			b.WriteRune(r)
			next.set(x, y, cur)
			adv := cur.Width
			if adv < 1 {
				adv = 1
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
