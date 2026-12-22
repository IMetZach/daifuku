package ui

import (
	"testing"
)

func TestSplitFixedPercentFlex(t *testing.T) {
	area := Rect{X: 2, Y: 3, W: 20, H: 10}
	got := Split(area, Horizontal, []Constraint{Fixed(4), Percent(50), Flex(1)}, 0)
	if len(got) != 3 {
		t.Fatalf("len %d", len(got))
	}
	if got[0] != (Rect{X: 2, Y: 3, W: 4, H: 10}) {
		t.Fatalf("fixed %+v", got[0])
	}
	if got[1].W != 10 {
		t.Fatalf("percent %+v", got[1])
	}
	if got[2].X != got[1].X+got[1].W || got[2].W != 6 {
		t.Fatalf("flex %+v", got[2])
	}
	if got[2].X+got[2].W != area.X+area.W {
		t.Fatalf("overflow %+v", got)
	}
}

func TestSplitVerticalGap(t *testing.T) {
	area := Rect{X: 0, Y: 0, W: 8, H: 11}
	got := Split(area, Vertical, []Constraint{Fixed(2), Flex(1), Fixed(2)}, 1)
	if got[0].H != 2 || got[2].H != 2 {
		t.Fatalf("fixed rows %+v", got)
	}
	if got[1].Y != 3 || got[1].H != 5 {
		t.Fatalf("middle %+v", got[1])
	}
	if got[2].Y != 9 {
		t.Fatalf("footer y %d", got[2].Y)
	}
	if got[2].Y+got[2].H != 11 {
		t.Fatalf("bottom %+v", got[2])
	}
}

func TestSplitRemainderNoGapOrOverflow(t *testing.T) {
	area := Rect{W: 5, H: 1}
	got := Split(area, Horizontal, []Constraint{Percent(50), Percent(50)}, 0)
	if got[0].W+got[1].W != 5 {
		t.Fatalf("percent fill %d+%d", got[0].W, got[1].W)
	}
	if got[1].X != got[0].W {
		t.Fatalf("gap %+v", got)
	}
	got = Split(Rect{W: 10, H: 1}, Horizontal, []Constraint{Flex(1), Flex(1), Flex(1)}, 0)
	sum := got[0].W + got[1].W + got[2].W
	if sum != 10 {
		t.Fatalf("flex fill %d %+v", sum, got)
	}
	if got[2].X+got[2].W != 10 {
		t.Fatalf("flex overflow %+v", got)
	}
}

func TestSplitMinMaxClamp(t *testing.T) {
	got := Split(Rect{W: 10, H: 1}, Horizontal, []Constraint{Flex(1).Min(6), Flex(1).Min(6)}, 0)
	if got[0].W+got[1].W != 10 {
		t.Fatalf("min overflow %+v", got)
	}
	if got[0].W < 1 || got[1].W < 1 {
		t.Fatalf("min collapse %+v", got)
	}
	got = Split(Rect{W: 20, H: 1}, Horizontal, []Constraint{Flex(1).Max(3), Flex(1)}, 0)
	if got[0].W != 3 {
		t.Fatalf("max %+v", got[0])
	}
	if got[1].W != 17 {
		t.Fatalf("rest %+v", got[1])
	}
	got = Split(Rect{W: 8, H: 1}, Horizontal, []Constraint{Fixed(10).Max(4), Flex(1)}, 0)
	if got[0].W != 4 || got[1].W != 4 {
		t.Fatalf("fixed max %+v", got)
	}
}

func TestSplitTinyAndZero(t *testing.T) {
	for _, area := range []Rect{{}, {W: 1, H: 1}, {W: 0, H: 4}, {W: 2, H: 0}} {
		got := Split(area, Horizontal, []Constraint{Flex(1), Flex(1)}, 1)
		if len(got) != 2 {
			t.Fatalf("len %+v", got)
		}
		for _, r := range got {
			if r.W < 0 || r.H < 0 {
				t.Fatalf("negative %+v", r)
			}
			if area.W > 0 && r.X+r.W > area.X+area.W {
				t.Fatalf("overflow area %+v rect %+v", area, r)
			}
		}
	}
	got := Split(Rect{W: 1, H: 1}, Horizontal, []Constraint{Fixed(1), Flex(1)}, 0)
	if got[0].W+got[1].W > 1 {
		t.Fatalf("tiny overflow %+v", got)
	}
}

func TestGridCellsGapsAndNested(t *testing.T) {
	g := Grid{
		Rows:   []Constraint{Fixed(2), Flex(1)},
		Cols:   []Constraint{Flex(1), Flex(1)},
		Gap:    1,
		RowGap: 1,
		ColGap: 1,
	}
	area := Rect{W: 11, H: 8}
	cells := g.Cells(area)
	if len(cells) != 2 || len(cells[0]) != 2 {
		t.Fatalf("cells %+v", cells)
	}
	if cells[0][0].H != 2 || cells[0][0].Y != 0 {
		t.Fatalf("top %+v", cells[0][0])
	}
	if cells[1][0].Y != 3 {
		t.Fatalf("row gap %+v", cells[1][0])
	}
	if cells[0][1].X != cells[0][0].W+1 {
		t.Fatalf("col gap %+v", cells[0])
	}
	if cells[1][1].X+cells[1][1].W != 11 || cells[1][1].Y+cells[1][1].H != 8 {
		t.Fatalf("far corner %+v", cells[1][1])
	}

	nested := Grid{
		Rows: []Constraint{Flex(1)},
		Cols: []Constraint{Flex(1), Flex(1)},
	}
	outer := Grid{
		Rows: []Constraint{Flex(1)},
		Cols: []Constraint{Fixed(4), Flex(1)},
		Children: []GridChild{
			{Row: 0, Col: 0},
			{Row: 0, Col: 1, Nested: &nested},
		},
	}
	placed := outer.Place(Rect{W: 14, H: 4})
	if len(placed) != 2 || placed[0].W != 4 {
		t.Fatalf("place %+v", placed)
	}
	inner := outer.NestedRects(Rect{W: 14, H: 4}, 1)
	if len(inner) != 2 {
		t.Fatalf("nested %+v", inner)
	}
	if inner[0].X != placed[1].X || inner[1].X+inner[1].W != placed[1].X+placed[1].W {
		t.Fatalf("nested span %+v in %+v", inner, placed[1])
	}
}

func TestGridEmptyTracksAndSpan(t *testing.T) {
	g := Grid{Children: []GridChild{{Row: 0, Col: 0, ColSpan: 2}}}
	placed := g.Place(Rect{W: 6, H: 3})
	if len(placed) != 1 || placed[0].W != 6 || placed[0].H != 3 {
		t.Fatalf("span %+v", placed)
	}
	cells := Grid{}.Place(Rect{W: 4, H: 2})
	if len(cells) != 1 || cells[0] != (Rect{W: 4, H: 2}) {
		t.Fatalf("fill %+v", cells)
	}
}

func TestLayoutSyncReusesPlanes(t *testing.T) {
	scr, parent, _ := openUI(t, 20, 8, false)
	lay, err := NewLayout(parent, 3)
	if err != nil {
		t.Fatal(err)
	}
	planes := lay.Planes()
	p0, p1, p2 := planes[0], planes[1], planes[2]
	rects := Split(Rect{W: 20, H: 8}, Horizontal, []Constraint{Fixed(4), Flex(1), Fixed(4)}, 1)
	lay.Sync(rects)
	for i, p := range lay.Planes() {
		x, y := p.Origin()
		w, h := p.Size()
		if x != rects[i].X || y != rects[i].Y || w != rects[i].W || h != rects[i].H {
			t.Fatalf("sync %d got %d,%d %dx%d want %+v", i, x, y, w, h, rects[i])
		}
	}
	parent.Resize(10, 4)
	rects = Split(Rect{W: 10, H: 4}, Horizontal, []Constraint{Fixed(2), Flex(1), Fixed(2)}, 1)
	lay.Sync(rects)
	if lay.Planes()[0] != p0 || lay.Planes()[1] != p1 || lay.Planes()[2] != p2 {
		t.Fatal("sync replaced a plane")
	}
	tiny := Split(Rect{W: 1, H: 1}, Horizontal, []Constraint{Flex(1), Flex(1), Flex(1)}, 0)
	lay.Sync(tiny)
	hidden := 0
	for i, r := range tiny {
		if r.W < 1 || r.H < 1 {
			if _, ok := lay.Planes()[i].Cell(0, 0); !ok {
				t.Fatal("hidden plane was closed")
			}
			hidden++
		}
	}
	if hidden == 0 {
		t.Fatal("expected a collapsed track on a 1-wide split")
	}
	probe := scr.NewPlane(0, 0, 1, 1)
	// openUI plane + 3 layout planes + probe. A leak would raise Z further.
	if probe.Z() > 5 {
		t.Fatalf("leaked planes z=%d", probe.Z())
	}
	probe.Close()
	lay.Close()
	if _, ok := p0.Cell(0, 0); ok {
		t.Fatal("close left a plane")
	}
}

func TestSyncPlanesNilSafe(t *testing.T) {
	SyncPlanes(nil, nil)
	if _, err := NewLayout(nil, 1); err != ErrNilPlane {
		t.Fatalf("nil parent %v", err)
	}
}
