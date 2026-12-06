package cell

type buffer struct {
	w, h  int
	cells []Cell
}

func newBuffer(w, h int) *buffer {
	b := &buffer{
		w:     w,
		h:     h,
		cells: make([]Cell, w*h),
	}
	b.clear()
	return b
}

func (b *buffer) clear() {
	blank := blankCell()
	for i := range b.cells {
		b.cells[i] = blank
	}
}

func (b *buffer) clone() *buffer {
	n := &buffer{
		w:     b.w,
		h:     b.h,
		cells: make([]Cell, len(b.cells)),
	}
	copy(n.cells, b.cells)
	return n
}

func (b *buffer) resized(w, h int) *buffer {
	n := newBuffer(w, h)
	cw, ch := b.w, b.h
	if cw > w {
		cw = w
	}
	if ch > h {
		ch = h
	}
	for y := 0; y < ch; y++ {
		copy(n.cells[y*w:y*w+cw], b.cells[y*b.w:y*b.w+cw])
	}
	return n
}

func (b *buffer) at(x, y int) Cell {
	return b.cells[y*b.w+x]
}

func (b *buffer) set(x, y int, c Cell) {
	b.cells[y*b.w+x] = c
}

func blankRest(b *buffer, x, y int) bool {
	for i := x; i < b.w; i++ {
		if !isBlank(b.at(i, y)) {
			return false
		}
	}
	return true
}
