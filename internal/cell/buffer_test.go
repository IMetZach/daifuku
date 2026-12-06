package cell

import "testing"

func TestBufferSetAndClear(t *testing.T) {
	b := newBuffer(4, 2)
	if b.at(0, 0) != blankCell() {
		t.Fatalf("origin = %#v", b.at(0, 0))
	}
	c := Cell{Rune: 'Z', Width: 1, Attr: Bold, FG: Indexed(2)}
	b.set(3, 1, c)
	if got := b.at(3, 1); got != c {
		t.Fatalf("got %#v", got)
	}
	b.clear()
	if b.at(3, 1) != blankCell() {
		t.Fatal("clear did not blank the cell")
	}
}

func TestBufferResizeKeepsOverlap(t *testing.T) {
	b := newBuffer(3, 2)
	b.set(0, 0, Cell{Rune: 'A', Width: 1})
	b.set(2, 1, Cell{Rune: 'B', Width: 1})

	shrunk := b.resized(2, 2)
	if shrunk.w != 2 || shrunk.h != 2 {
		t.Fatalf("size %dx%d", shrunk.w, shrunk.h)
	}
	if shrunk.at(0, 0).Rune != 'A' {
		t.Fatal("lost A")
	}
	if shrunk.at(1, 1).Rune != ' ' {
		t.Fatal("clipped B should be gone and the new cell blank")
	}

	grown := b.resized(4, 3)
	if grown.at(0, 0).Rune != 'A' || grown.at(2, 1).Rune != 'B' {
		t.Fatal("overlap was not copied")
	}
	if grown.at(3, 2) != blankCell() {
		t.Fatal("new cell is not blank")
	}
}

func TestDisplaySetIgnoresOutOfRangeAndControls(t *testing.T) {
	d := NewDisplay(3, 2)
	d.SetCell(-1, 0, 'A', Style{})
	d.SetCell(0, 5, 'B', Style{})
	d.SetCell(1, 0, '\n', Style{})
	d.SetString(0, 0, "ab\ncd", Style{})
	// Column 2 already holds 'c'. This clips to the single cell that fits.
	d.SetString(2, 0, "xyz", Style{})
	d.SetString(0, -1, "nope", Style{})

	var got []rune
	for _, xy := range [][2]int{{0, 0}, {1, 0}, {2, 0}} {
		got = append(got, d.front.at(xy[0], xy[1]).Rune)
	}
	if string(got) != "abx" {
		t.Fatalf("row %q", string(got))
	}
	if d.front.at(0, 1).Rune != ' ' {
		t.Fatal("newline should not have moved to the next row")
	}
}
