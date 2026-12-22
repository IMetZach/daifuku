package plane

import (
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"

	"github.com/IMetZach/daifuku/internal/cell"
)

func TestStackPassthroughAndMove(t *testing.T) {
	root := NewRoot(6, 3)
	root.SetString(0, 0, "abcdef", cell.Style{})
	top := root.NewChild(1, 0, 2, 1)
	if !top.Passthrough() {
		t.Fatal("child base should pass through")
	}
	before := Composite(root)
	ghost := root.NewChild(3, 1, 2, 1)
	if !reflect.DeepEqual(before, Composite(root)) {
		t.Fatal("empty passthrough plane changed the grid")
	}
	ghost.Close()

	top.SetCell(0, 0, 'X', cell.Style{}.WithFG(cell.Indexed(1)))
	top.SetCell(1, 0, 'Y', cell.Style{})
	got := Composite(root)
	if got[0].Rune != 'a' || got[1].Rune != 'X' || got[2].Rune != 'Y' || got[3].Rune != 'd' {
		t.Fatalf("stack %#v", runes(got[:4]))
	}
	top.Move(0, 1)
	got = Composite(root)
	if got[1].Rune != 'b' || got[6].Rune != 'X' {
		t.Fatalf("after move row0 %q row1 %q", runes(got[:6]), runes(got[6:12]))
	}
}

func TestCodePointFamilyOccupiesSixColumns(t *testing.T) {
	root := NewRoot(8, 1)
	root.SetGraphemeClustering(false)
	const family = "👨‍👩‍👧"
	root.SetString(0, 0, family, cell.Style{})
	got := Composite(root)
	if got[0].Width != 2 || got[2].Width != 2 || got[4].Width != 2 {
		t.Fatalf("widths %d %d %d", got[0].Width, got[2].Width, got[4].Width)
	}
	if got[0].Cluster+got[2].Cluster+got[4].Cluster != family {
		t.Fatalf("clusters %q %q %q", got[0].Cluster, got[2].Cluster, got[4].Cluster)
	}
	root.SetString(6, 0, "Z", cell.Style{})
	got = Composite(root)
	if got[6].Rune != 'Z' || got[6].Width != 1 {
		t.Fatalf("follow %#v", got[6])
	}
}

func TestWideStraddleBecomesSpace(t *testing.T) {
	root := NewRoot(4, 1)
	root.SetString(0, 0, "あab", cell.Style{}.WithBG(cell.Indexed(2)))
	top := root.NewChild(1, 0, 1, 1)
	top.SetCell(0, 0, 'X', cell.Style{})
	got := Composite(root)
	if got[0].Width != 1 || got[0].Rune != ' ' || got[0].BG != cell.Indexed(2) {
		t.Fatalf("torn wide primary %#v", got[0])
	}
	if got[1].Rune != 'X' || got[1].Width != 1 {
		t.Fatalf("cover %#v", got[1])
	}
	if got[2].Rune != 'a' || got[3].Rune != 'b' {
		t.Fatalf("tail %#v %#v", got[2], got[3])
	}
	if !wellFormed(got, 4, 1) {
		t.Fatal("grid is not well formed")
	}
}

func TestSubplaneIsClippedToParent(t *testing.T) {
	root := NewRoot(8, 3)
	parent := root.NewChild(2, 1, 3, 2)
	parent.SetBase(cell.Style{}.WithBG(cell.Indexed(4)))
	child := parent.NewChild(2, 0, 3, 1)
	child.Fill(cell.Style{}.WithFG(cell.Indexed(1)))
	child.SetCell(0, 0, 'Z', cell.Style{})
	got := Composite(root)
	// Parent covers x=2,3,4 at y=1. Child wants screen x=4,5,6.
	if got[1*8+4].Rune != 'Z' {
		t.Fatalf("inside clip %#v", got[1*8+4])
	}
	if got[1*8+5].Rune != ' ' || got[1*8+5].FG.Kind != cell.ColorDefault {
		t.Fatalf("outside parent %#v", got[1*8+5])
	}
	if got[1*8+2].BG != cell.Indexed(4) {
		t.Fatalf("parent base %#v", got[1*8+2])
	}
}

func TestEraseHoleAndResizeCutsWide(t *testing.T) {
	root := NewRoot(4, 1)
	p := root.NewChild(0, 0, 4, 1)
	p.SetBase(cell.Style{}.WithBG(cell.Indexed(3)))
	p.SetString(0, 0, "あ", cell.Style{})
	p.Erase(1, 0)
	got := Composite(root)
	if got[0].Rune != ' ' || got[0].BG.Kind != cell.ColorDefault {
		t.Fatalf("hole should show root, got %#v", got[0])
	}
	if got[1].BG.Kind != cell.ColorDefault {
		t.Fatalf("erased continuation %#v", got[1])
	}
	q := root.NewChild(0, 0, 3, 1)
	q.SetString(1, 0, "あ", cell.Style{}.WithFG(cell.Indexed(5)))
	q.Resize(2, 1)
	got = Composite(root)
	if got[1].Width != 1 || got[1].Rune != ' ' || got[1].FG != cell.Indexed(5) {
		t.Fatalf("resized wide %#v", got[1])
	}
	if !wellFormed(got, 4, 1) {
		t.Fatal("not well formed")
	}
}

func TestZOrderRaiseLower(t *testing.T) {
	root := NewRoot(1, 1)
	a := root.NewChild(0, 0, 1, 1)
	b := root.NewChild(0, 0, 1, 1)
	a.SetCell(0, 0, 'A', cell.Style{})
	b.SetCell(0, 0, 'B', cell.Style{})
	if Composite(root)[0].Rune != 'B' {
		t.Fatal("later child should be on top")
	}
	a.Raise()
	if Composite(root)[0].Rune != 'A' {
		t.Fatal("raise")
	}
	a.Lower()
	if Composite(root)[0].Rune != 'B' {
		t.Fatal("lower")
	}
	a.SetZ(10)
	if Composite(root)[0].Rune != 'A' {
		t.Fatal("set z")
	}
}

func TestCloseDropsPlane(t *testing.T) {
	root := NewRoot(2, 1)
	p := root.NewChild(0, 0, 1, 1)
	p.SetCell(0, 0, 'Q', cell.Style{})
	child := p.NewChild(1, 0, 1, 1)
	child.SetCell(0, 0, 'R', cell.Style{})
	p.Close()
	got := Composite(root)
	if got[0].Rune != ' ' || got[1].Rune != ' ' {
		t.Fatalf("closed plane still visible %#v", got)
	}
	if !p.Closed() || !child.Closed() {
		t.Fatal("close should include children")
	}
}

func TestWidth1Oracle(t *testing.T) {
	cfg := &quick.Config{MaxCount: 80}
	err := quick.Check(func(seed int64) bool {
		rng := rand.New(rand.NewSource(seed))
		root := randomWidth1(rng)
		got := Composite(root)
		again := Composite(root)
		w, h := root.Size()
		if !reflect.DeepEqual(got, again) || !wellFormed(got, w, h) {
			return false
		}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if got[y*w+x] != oracle(root, x, y) {
					return false
				}
			}
		}
		ghost := root.NewChild(0, 0, 1, 1)
		same := reflect.DeepEqual(got, Composite(root))
		ghost.Close()
		return same
	}, cfg)
	if err != nil {
		t.Fatal(err)
	}
}

func TestWideCompositeWellFormed(t *testing.T) {
	err := quick.Check(func(seed int64) bool {
		rng := rand.New(rand.NewSource(seed))
		w := 1 + rng.Intn(12)
		h := 1 + rng.Intn(6)
		root := NewRoot(w, h)
		samples := []string{"a", "あ", "😀", "café", "👨‍👩‍👧", " ", "本"}
		root.SetString(0, 0, samples[rng.Intn(len(samples))], cell.Style{})
		for i := 0; i < rng.Intn(4); i++ {
			cw := 1 + rng.Intn(w)
			ch := 1 + rng.Intn(h)
			p := root.NewChild(rng.Intn(w+1)-1, rng.Intn(h+1)-1, cw, ch)
			if rng.Intn(2) == 0 {
				p.SetBase(cell.Style{}.WithBG(cell.Indexed(uint8(rng.Intn(8)))))
			}
			p.SetString(rng.Intn(cw), rng.Intn(ch), samples[rng.Intn(len(samples))], cell.Style{}.WithFG(cell.Indexed(uint8(rng.Intn(16)))))
			if rng.Intn(3) == 0 {
				p.Erase(rng.Intn(cw), rng.Intn(ch))
			}
		}
		got := Composite(root)
		return wellFormed(got, w, h)
	}, &quick.Config{MaxCount: 80})
	if err != nil {
		t.Fatal(err)
	}
}

func randomWidth1(rng *rand.Rand) *Plane {
	w := 1 + rng.Intn(8)
	h := 1 + rng.Intn(6)
	root := NewRoot(w, h)
	for i := 0; i < rng.Intn(w*h+1); i++ {
		root.SetCell(rng.Intn(w), rng.Intn(h), rune('A'+rng.Intn(26)), randStyle(rng))
	}
	parents := []*Plane{root}
	for i := 0; i < rng.Intn(5); i++ {
		parent := parents[rng.Intn(len(parents))]
		pw, ph := parent.Size()
		cw := 1 + rng.Intn(4)
		ch := 1 + rng.Intn(3)
		p := parent.NewChild(rng.Intn(pw+2)-1, rng.Intn(ph+2)-1, cw, ch)
		switch rng.Intn(3) {
		case 0:
			p.SetBase(randStyle(rng))
		case 1:
			p.Fill(randStyle(rng))
		}
		for k := 0; k < rng.Intn(cw*ch+1); k++ {
			p.SetCell(rng.Intn(cw), rng.Intn(ch), rune('a'+rng.Intn(26)), randStyle(rng))
		}
		if rng.Intn(4) == 0 {
			p.Erase(rng.Intn(cw), rng.Intn(ch))
		}
		if rng.Intn(4) == 0 {
			p.SetZ(rng.Intn(5) - 1)
		}
		parents = append(parents, p)
	}
	return root
}

func randStyle(rng *rand.Rand) cell.Style {
	return cell.Style{}.WithFG(cell.Indexed(uint8(rng.Intn(16)))).WithBG(cell.Indexed(uint8(rng.Intn(8))))
}

func oracle(root *Plane, sx, sy int) cell.Cell {
	w, h := root.Size()
	var best *Plane
	var bestCell cell.Cell
	root.each(func(p *Plane) {
		if !inRect(sx, sy, p.clip(w, h)) {
			return
		}
		ox, oy := p.screenOrigin()
		g, ok, _ := p.glyph(sx-ox, sy-oy)
		if !ok || g.Width != 1 {
			return
		}
		if best == nil || beats(p, best) {
			best = p
			bestCell = g
		}
	})
	if best == nil {
		return cell.Cell{Cluster: " ", Rune: ' ', Width: 1}
	}
	return bestCell
}

func beats(a, b *Plane) bool {
	if a.isRoot {
		return false
	}
	if b.isRoot {
		return true
	}
	if ap, bp := a.PileOrder(), b.PileOrder(); ap != bp {
		return ap > bp
	}
	if a.pileRoot != b.pileRoot {
		return b.pileRoot
	}
	if a.z != b.z {
		return a.z > b.z
	}
	return a.seq > b.seq
}

func TestPileOrderBeatsDefaultZ(t *testing.T) {
	root := NewRoot(2, 1)
	low := root.NewChild(0, 0, 1, 1)
	low.SetCell(0, 0, 'A', cell.Style{})
	low.SetZ(50)
	pile := NewPileRoot(0, 0, 2, 1)
	top := pile.NewChild(0, 0, 1, 1)
	top.SetCell(0, 0, 'B', cell.Style{})
	got := CompositeRoots([]*Plane{root, pile})
	if got[0].Rune != 'B' {
		t.Fatalf("higher pile should cover default z, got %#v", got[0])
	}
	pile.SetPileOrder(-1)
	got = CompositeRoots([]*Plane{root, pile})
	if got[0].Rune != 'A' {
		t.Fatalf("lowered pile %#v", got[0])
	}
	pile.Close()
	got = CompositeRoots([]*Plane{root, pile})
	if got[0].Rune != 'A' {
		t.Fatalf("closed pile still painted %#v", got[0])
	}
}

func TestPileClipAndIndependence(t *testing.T) {
	root := NewRoot(6, 2)
	root.SetString(0, 0, "abcdef", cell.Style{})
	pile := NewPileRoot(2, 0, 2, 1)
	child := pile.NewChild(0, 0, 4, 1)
	child.SetString(0, 0, "WXYZ", cell.Style{})
	got := CompositeRoots([]*Plane{root, pile})
	if got[0].Rune != 'a' || got[1].Rune != 'b' || got[2].Rune != 'W' || got[3].Rune != 'X' || got[4].Rune != 'e' {
		t.Fatalf("clip %q", runes(got[:6]))
	}
	other := root.NewChild(0, 1, 1, 1)
	other.SetCell(0, 0, 'Q', cell.Style{})
	got = CompositeRoots([]*Plane{root, pile})
	if got[6].Rune != 'Q' {
		t.Fatalf("default pile plane missing %#v", got[6])
	}
	pile.Move(0, 1)
	got = CompositeRoots([]*Plane{root, pile})
	if got[0].Rune != 'a' || got[6].Rune != 'W' || got[7].Rune != 'X' {
		t.Fatalf("moved pile %q / %q", runes(got[:6]), runes(got[6:]))
	}
}

func wellFormed(cells []cell.Cell, w, h int) bool {
	if len(cells) != w*h {
		return false
	}
	for y := 0; y < h; y++ {
		x := 0
		for x < w {
			c := cells[y*w+x]
			if c.Width < 1 || x+c.Width > w {
				return false
			}
			for i := 1; i < c.Width; i++ {
				if cells[y*w+x+i].Width != 0 {
					return false
				}
			}
			x += c.Width
		}
	}
	return true
}

func runes(cells []cell.Cell) string {
	b := make([]rune, len(cells))
	for i, c := range cells {
		b[i] = c.Rune
	}
	return string(b)
}
