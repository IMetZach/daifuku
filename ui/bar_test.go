package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestBarNil(t *testing.T) {
	if _, err := NewBar(nil, BarOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestBarStatusRender(t *testing.T) {
	_, p, _ := openUI(t, 30, 1, false)
	bar, err := NewBar(p, BarOptions{Left: "left", Middle: "mid", Right: "right"})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	row := planeRow(p, 0)
	if !strings.Contains(row, "left") || !strings.Contains(row, "mid") || !strings.Contains(row, "right") {
		t.Fatalf("segments %q", row)
	}
	c, ok := p.Cell(0, 0)
	if !ok || c.Style.Attr&daifuku.Reverse == 0 {
		t.Fatal("bar row is not filled")
	}
	if daifuku.StringWidth(strings.TrimRight(row, " ")) < 5 {
		t.Fatalf("short row %q", row)
	}
	// Full-width: last cell is drawn.
	last, ok := p.Cell(29, 0)
	if !ok || !last.Drawn {
		t.Fatal("row is not full width")
	}
}

func TestBarMenuKeysAndResize(t *testing.T) {
	_, p, _ := openUI(t, 40, 1, false)
	bar, err := NewBar(p, BarOptions{
		Items: []BarItem{{Label: "File"}, {Label: "Edit"}, {Label: "Help", Disabled: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	if !strings.Contains(planeRow(p, 0), "File") {
		t.Fatalf("items %q", planeRow(p, 0))
	}
	if !bar.Offer(keyCode(daifuku.KeyRight)) {
		t.Fatal("right")
	}
	if bar.Active() != 1 {
		t.Fatalf("active %d", bar.Active())
	}
	if !bar.Offer(keyCode(daifuku.KeyRight)) {
		t.Fatal("skip disabled")
	}
	if bar.Active() != 0 {
		t.Fatalf("wrapped to %d", bar.Active())
	}
	bar.Offer(keyCode(daifuku.KeyEnter))
	got, ok := bar.Chosen()
	if !ok || got != 0 {
		t.Fatalf("chosen %d %v", got, ok)
	}
	p.Resize(20, 1)
	bar.Draw()
	if !strings.Contains(planeRow(p, 0), "File") {
		t.Fatalf("resize %q", planeRow(p, 0))
	}
}

func TestBarMouseOptIn(t *testing.T) {
	_, p, _ := openUI(t, 40, 1, false)
	bar, err := NewBar(p, BarOptions{Items: []BarItem{{Label: "File"}, {Label: "Edit"}}})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	if bar.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled without tracking")
	}

	_, p, _ = openUI(t, 40, 1, true)
	bar, err = NewBar(p, BarOptions{Items: []BarItem{{Label: "File"}, {Label: "Edit"}}})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	if !bar.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	got, ok := bar.Chosen()
	if !ok || got != 0 {
		t.Fatalf("click chosen %d %v", got, ok)
	}
}
