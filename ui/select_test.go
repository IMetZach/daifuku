package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestSelectNil(t *testing.T) {
	if _, err := NewSelect(nil, SelectOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestSelectCycle(t *testing.T) {
	_, p, _ := openUI(t, 24, 1, false)
	sel, err := NewSelect(p, SelectOptions{
		Label:  "Color",
		Values: []string{"red", "green", "blue"},
	})
	if err != nil {
		t.Fatal(err)
	}
	sel.SetFocused(true)
	sel.Draw()
	row := planeRow(p, 0)
	if !strings.Contains(row, "‹ Color: red ›") {
		t.Fatalf("caption %q", row)
	}
	sel.Offer(keyCode(daifuku.KeyRight))
	if sel.Value() != "green" || sel.Selected() != 1 {
		t.Fatalf("right %s %d", sel.Value(), sel.Selected())
	}
	sel.Offer(keyRune(' '))
	if sel.Value() != "blue" {
		t.Fatalf("space %s", sel.Value())
	}
	sel.Offer(keyCode(daifuku.KeyEnter))
	if sel.Value() != "red" {
		t.Fatalf("enter wrap %s", sel.Value())
	}
	sel.Offer(keyCode(daifuku.KeyLeft))
	if sel.Value() != "blue" {
		t.Fatalf("left %s", sel.Value())
	}
	sel.SetSelected(1)
	if sel.Value() != "green" {
		t.Fatalf("set %s", sel.Value())
	}
	sel.SetValue("blue")
	if sel.Selected() != 2 {
		t.Fatalf("set value %d", sel.Selected())
	}
}

func TestSelectMouse(t *testing.T) {
	_, p, _ := openUI(t, 24, 1, false)
	sel, err := NewSelect(p, SelectOptions{Values: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	sel.Draw()
	if sel.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse without tracking")
	}
	if sel.Value() != "a" {
		t.Fatalf("ignored click %s", sel.Value())
	}

	_, p, _ = openUI(t, 24, 1, true)
	sel, err = NewSelect(p, SelectOptions{Values: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	sel.Draw()
	if !sel.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if sel.Value() != "b" {
		t.Fatalf("click cycle %s", sel.Value())
	}
}
