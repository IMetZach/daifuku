package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestButtonBarNil(t *testing.T) {
	if _, err := NewButtonBar(nil, ButtonBarOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestButtonBarKeysAndRender(t *testing.T) {
	_, p, _ := openUI(t, 40, 1, false)
	bar, err := NewButtonBar(p, ButtonBarOptions{
		Focused: true,
		Buttons: []Button{{Label: "OK"}, {Label: "Cancel"}, {Label: "Later", Disabled: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	row := planeRow(p, 0)
	if !strings.Contains(row, "[ OK ]") || !strings.Contains(row, "[ Cancel ]") {
		t.Fatalf("buttons %q", row)
	}
	c, _ := p.Cell(0, 0)
	if c.Style.Attr&daifuku.Reverse == 0 {
		t.Fatal("focused button")
	}
	bar.Offer(keyCode(daifuku.KeyRight))
	if bar.Active() != 1 {
		t.Fatalf("right %d", bar.Active())
	}
	bar.Offer(keyCode(daifuku.KeyTab))
	if bar.Active() != 0 {
		t.Fatalf("tab skip disabled %d", bar.Active())
	}
	bar.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyTab, Mod: daifuku.ModShift}})
	if bar.Active() != 1 {
		t.Fatalf("shift-tab %d", bar.Active())
	}
	bar.Offer(keyCode(daifuku.KeyLeft))
	bar.Offer(keyRune(' '))
	got, ok := bar.Chosen()
	if !ok || got != 0 {
		t.Fatalf("space %d %v", got, ok)
	}
	bar.Offer(keyCode(daifuku.KeyEnter))
}

func TestButtonBarMouseAndResize(t *testing.T) {
	_, p, _ := openUI(t, 40, 1, false)
	bar, err := NewButtonBar(p, ButtonBarOptions{
		Focused: true,
		Buttons: []Button{{Label: "OK"}, {Label: "Cancel"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	if bar.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse without tracking")
	}

	_, p, _ = openUI(t, 40, 1, true)
	bar, err = NewButtonBar(p, ButtonBarOptions{
		Focused: true,
		Buttons: []Button{{Label: "OK"}, {Label: "Cancel"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bar.Draw()
	if !bar.Offer(mouseAt(10, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	got, ok := bar.Chosen()
	if !ok || got != 1 {
		t.Fatalf("click %d %v row %q", got, ok, planeRow(p, 0))
	}
	p.Resize(12, 1)
	bar.Draw()
	if !strings.Contains(planeRow(p, 0), "OK") {
		t.Fatalf("resize %q", planeRow(p, 0))
	}
}
