package daifuku

import (
	"bytes"
	"hash/fnv"
	"image"
	"image/png"
	"sort"

	"github.com/IMetZach/daifuku/internal/caps"
	"github.com/IMetZach/daifuku/internal/gfx"
	"github.com/IMetZach/daifuku/internal/plane"
	"github.com/IMetZach/daifuku/internal/profile"
	"github.com/IMetZach/daifuku/internal/term"
)

// maxImagePixels caps one picture. A larger buffer is rejected rather than
// decoded into a multi-megabyte terminal sequence.
const maxImagePixels = 4096 * 4096

// ImageID identifies one picture on a screen. Zero is never a live id.
type ImageID uint32

// Image is an RGBA picture placed on a plane. Pixels is row-major,
// non-premultiplied, and PixW*PixH*4 bytes long. X and Y are the plane's
// top-left cell. Columns and Rows are the cell rectangle; zero derives
// them from the pixel size and the detected cell size (8 by 16 when the
// terminal did not report one). Z is the Kitty stacking order: negative
// draws under text. Protocols without z-index paint in increasing Z
// after the cell diff.
type Image struct {
	ID            ImageID
	X, Y          int
	Columns, Rows int
	PixW, PixH    int
	Z             int
	Pixels        []byte
}

// PutImage registers or replaces a picture on this plane. An ID of zero
// allocates one. The pixels are copied. The terminal is updated on the
// next Flush. ErrNoGraphics means the screen has no pixel protocol;
// ErrBadImage means the buffer does not match PixW and PixH.
func (p *Plane) PutImage(img Image) (ImageID, error) {
	if p == nil || p.s == nil {
		return 0, ErrClosed
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.s.closed || p.p == nil {
		return 0, ErrClosed
	}
	return p.s.putImage(p.p, img)
}

// DeleteImage removes a picture placed on this plane. The id is ignored
// when it was placed on a different plane. The next Flush drops it.
func (p *Plane) DeleteImage(id ImageID) {
	if p == nil || p.s == nil || id == 0 {
		return
	}
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	sl := p.s.images.slots[id]
	if sl == nil || sl.plane != p.p {
		return
	}
	sl.deleted = true
}

// DeleteImages removes every picture on the screen. The next Flush drops
// them. A nil screen does nothing.
func (s *Screen) DeleteImages() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sl := range s.images.slots {
		sl.deleted = true
	}
}

type imageSlot struct {
	id                 ImageID
	plane              *plane.Plane
	x, y               int
	cols, rows         int
	pixW, pixH         int
	z                  int
	pixels             []byte
	hash               uint64
	sent               bool
	sentHash           uint64
	sentX, sentY       int
	sentCols, sentRows int
	sentZ              int
	deleted            bool
}

type imageTable struct {
	slots map[ImageID]*imageSlot
	next  ImageID
	used  bool
}

func (t *imageTable) alloc() ImageID {
	if t.slots == nil {
		t.slots = map[ImageID]*imageSlot{}
	}
	for {
		t.next++
		if t.next == 0 {
			t.next = 1
		}
		if _, ok := t.slots[t.next]; !ok {
			return t.next
		}
	}
}

func (s *Screen) putImage(pl *plane.Plane, img Image) (ImageID, error) {
	if s.prof.Graphics == profile.GraphicsNone {
		return 0, ErrNoGraphics
	}
	if img.PixW < 1 || img.PixH < 1 || img.PixW > maxImagePixels || img.PixH > maxImagePixels/img.PixW {
		return 0, ErrBadImage
	}
	if len(img.Pixels) != img.PixW*img.PixH*4 {
		return 0, ErrBadImage
	}
	if s.images.slots == nil {
		s.images.slots = map[ImageID]*imageSlot{}
	}
	id := img.ID
	if id == 0 {
		id = s.images.alloc()
	} else if s.images.next < id {
		s.images.next = id
	}
	sl := s.images.slots[id]
	if sl == nil {
		sl = &imageSlot{id: id}
		s.images.slots[id] = sl
	}
	h := fnv.New64a()
	_, _ = h.Write(img.Pixels)
	sum := h.Sum64()
	sl.plane = pl
	sl.x, sl.y = img.X, img.Y
	sl.cols, sl.rows = img.Columns, img.Rows
	sl.pixW, sl.pixH = img.PixW, img.PixH
	sl.z = img.Z
	sl.deleted = false
	if !sl.sent || sl.hash != sum {
		sl.pixels = append([]byte(nil), img.Pixels...)
		sl.hash = sum
	}
	return id, nil
}

func (s *Screen) readCellPixels(cols, rows int) (int, int) {
	if s.fd < 0 || cols < 1 || rows < 1 {
		return 0, 0
	}
	pw, ph := term.PixelSize(s.fd)
	if pw < 1 || ph < 1 {
		return 0, 0
	}
	cw, ch := pw/cols, ph/rows
	if cw < 1 || ch < 1 {
		return 0, 0
	}
	return cw, ch
}

func (s *Screen) cellPx() (int, int) {
	if s.prof.CellPxW > 0 && s.prof.CellPxH > 0 {
		return s.prof.CellPxW, s.prof.CellPxH
	}
	return 8, 16
}

func absOrigin(p *plane.Plane) (int, int) {
	var x, y int
	for p != nil {
		ox, oy := p.Origin()
		x += ox
		y += oy
		p = p.Parent()
	}
	return x, y
}

func (s *Screen) imageBox(sl *imageSlot) (x, y, cols, rows int, ok bool) {
	if sl == nil || sl.plane == nil || sl.plane.Closed() {
		return 0, 0, 0, 0, false
	}
	ox, oy := absOrigin(sl.plane)
	x, y = ox+sl.x, oy+sl.y
	cols, rows = sl.cols, sl.rows
	cw, ch := s.cellPx()
	if cols <= 0 {
		cols = (sl.pixW + cw - 1) / cw
	}
	if rows <= 0 {
		rows = (sl.pixH + ch - 1) / ch
	}
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if x < 0 || y < 0 {
		return 0, 0, 0, 0, false
	}
	return x, y, cols, rows, true
}

func (s *Screen) sortedIDs() []ImageID {
	ids := make([]ImageID, 0, len(s.images.slots))
	for id := range s.images.slots {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := s.images.slots[ids[i]], s.images.slots[ids[j]]
		if a.z != b.z {
			return a.z < b.z
		}
		return ids[i] < ids[j]
	})
	return ids
}

func placeholderFits(cols, rows int) bool {
	if cols < 1 || rows < 1 {
		return false
	}
	_, _, _, _, ok := gfx.Placeholder(1, cols-1, rows-1)
	return ok
}

func (s *Screen) usePlaceholder(cols, rows int) bool {
	return s.prof.Graphics == profile.GraphicsKitty && s.prof.Placeholders && placeholderFits(cols, rows)
}

func (s *Screen) stampPlaceholders() {
	if s.engine == nil {
		return
	}
	sw, sh := s.engine.Size()
	for _, id := range s.sortedIDs() {
		sl := s.images.slots[id]
		if sl.deleted {
			continue
		}
		x, y, cols, rows, ok := s.imageBox(sl)
		if !ok || !s.usePlaceholder(cols, rows) {
			continue
		}
		for row := 0; row < rows; row++ {
			for col := 0; col < cols; col++ {
				if x+col >= sw || y+row >= sh {
					continue
				}
				cluster, r, g, b, ok := gfx.Placeholder(uint32(id), col, row)
				if !ok {
					continue
				}
				s.engine.PlaceExact(x+col, y+row, cluster, RGB(r, g, b))
			}
		}
	}
}

// sixelNeedsClear reports whether a Sixel or iTerm2 picture moved, was
// removed, or its plane closed. Those protocols have no delete command, so
// the next flush clears the screen and redraws. A pixel change at the same
// cell rectangle just paints over the old picture.
func (s *Screen) sixelNeedsClear() bool {
	if s.prof.Graphics != profile.GraphicsSixel && s.prof.Graphics != profile.GraphicsITerm2 {
		return false
	}
	for _, sl := range s.images.slots {
		if sl.deleted || sl.plane == nil || sl.plane.Closed() {
			if sl.sent {
				return true
			}
			continue
		}
		x, y, cols, rows, ok := s.imageBox(sl)
		if !ok {
			if sl.sent {
				return true
			}
			continue
		}
		if sl.sent && (sl.sentX != x || sl.sentY != y || sl.sentCols != cols || sl.sentRows != rows) {
			return true
		}
	}
	return false
}

func (s *Screen) markInlineUnsent() {
	for _, sl := range s.images.slots {
		if !sl.deleted && sl.plane != nil && !sl.plane.Closed() {
			sl.sent = false
		}
	}
}

// emitGraphics writes protocol bytes for pictures that changed. It reports
// whether the hardware cursor was moved. Kitty replies are suppressed (q=2).
func (s *Screen) emitGraphics(buf, inline *bytes.Buffer) bool {
	if s.prof.Graphics == profile.GraphicsNone || len(s.images.slots) == 0 {
		return false
	}
	moved := false
	var drop []ImageID
	for _, id := range s.sortedIDs() {
		sl := s.images.slots[id]
		gone := sl.deleted || sl.plane == nil || sl.plane.Closed()
		if gone {
			if sl.sent && s.prof.Graphics == profile.GraphicsKitty {
				s.writeGfx(buf, gfx.KittyDelete(uint32(id), true, 2), true)
			}
			drop = append(drop, id)
			continue
		}
		x, y, cols, rows, ok := s.imageBox(sl)
		if !ok {
			if sl.sent && s.prof.Graphics == profile.GraphicsKitty {
				s.writeGfx(buf, gfx.KittyDelete(uint32(id), true, 2), true)
			}
			drop = append(drop, id)
			continue
		}
		pixelsChanged := !sl.sent || sl.hash != sl.sentHash
		geomChanged := !sl.sent || sl.sentX != x || sl.sentY != y || sl.sentCols != cols || sl.sentRows != rows || sl.sentZ != sl.z
		switch s.prof.Graphics {
		case profile.GraphicsKitty:
			if s.usePlaceholder(cols, rows) {
				if pixelsChanged {
					if seq, err := gfx.KittyTransmit(uint32(id), sl.pixW, sl.pixH, sl.pixels, 2); err == nil {
						s.writeGfx(buf, seq, true)
					}
				}
				// Retransmitting deletes the virtual placement, so a new
				// one is required. A size change needs one too. Moving the
				// cells does not: the placeholders travel with the diff.
				if pixelsChanged || sl.sentCols != cols || sl.sentRows != rows || !sl.sent {
					s.writeGfx(buf, gfx.KittyVirtual(uint32(id), cols, rows, 2), true)
				}
			} else {
				if pixelsChanged {
					if seq, err := gfx.KittyTransmit(uint32(id), sl.pixW, sl.pixH, sl.pixels, 2); err == nil {
						s.writeGfx(buf, seq, true)
					}
				}
				if pixelsChanged || geomChanged {
					buf.WriteString(caps.CUP(y+1, x+1))
					s.writeGfx(buf, gfx.KittyPlace(uint32(id), 1, cols, rows, sl.z, 2), true)
					moved = true
				}
			}
		case profile.GraphicsSixel:
			if pixelsChanged || geomChanged {
				colors := s.prof.SixelColors
				if colors <= 0 {
					colors = gfx.MaxSixelColors
				}
				seq, err := gfx.EncodeSixel(sl.pixels, sl.pixW, sl.pixH, colors)
				if err == nil {
					// CUP stays in the cell update. The DCS is written by
					// itself afterwards. Foot draws a few pixels wide when
					// the cursor move and the Sixel share one read.
					buf.WriteString(caps.CUP(y+1, x+1))
					s.writeGfx(inline, seq, false)
					moved = true
				}
			}
		case profile.GraphicsITerm2:
			if pixelsChanged || geomChanged {
				pngBytes, err := rgbaPNG(sl.pixels, sl.pixW, sl.pixH)
				if err == nil {
					buf.WriteString(caps.CUP(y+1, x+1))
					s.writeGfx(inline, gfx.EncodeITerm(pngBytes, cols, rows, false), true)
					moved = true
				}
			}
		}
		sl.sent = true
		sl.sentHash = sl.hash
		sl.sentX, sl.sentY = x, y
		sl.sentCols, sl.sentRows = cols, rows
		sl.sentZ = sl.z
	}
	for _, id := range drop {
		delete(s.images.slots, id)
	}
	return moved
}

func (s *Screen) writeGfx(buf *bytes.Buffer, seq []byte, wrap bool) {
	if len(seq) == 0 {
		return
	}
	if wrap && s.prof.Passthrough {
		seq = gfx.WrapTmuxSequences(seq)
	}
	buf.Write(seq)
	s.images.used = true
}

func (s *Screen) graphicsCleanup() string {
	if s.prof.Graphics != profile.GraphicsKitty || !s.images.used {
		return ""
	}
	seq := gfx.KittyDeleteAll(true, 2)
	if s.prof.Passthrough {
		seq = gfx.WrapTmux(seq)
	}
	return string(seq)
}

func rgbaPNG(pix []byte, w, h int) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	copy(img.Pix, pix)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
