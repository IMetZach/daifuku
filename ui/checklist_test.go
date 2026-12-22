package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func sampleChecks() []CheckItem {
	return []CheckItem{
		{Label: "alpha"},
		{Label: "bravo", Checked: true},
		{Label: "charlie"},
		{Label: "delta"},
		{Label: "echo"},
	}
}

func TestCheckListNil(t *testing.T) {
	if _, err := NewCheckList(nil, CheckListOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestCheckListKeysAndRender(t *testing.T) {
	_, p, _ := openUI(t, 20, 3, false)
	list, err := NewCheckList(p, CheckListOptions{Items: sampleChecks(), Focused: true})
	if err != nil {
		t.Fatal(err)
	}
	list.Draw()
	text := planeText(p)
	if !strings.Contains(text, "[ ] alpha") || !strings.Contains(text, "[x] bravo") {
		t.Fatalf("marks\n%s", text)
	}
	c, _ := p.Cell(0, 0)
	if c.Style.Attr&daifuku.Reverse == 0 {
		t.Fatal("focused cursor is not reverse")
	}
	list.Offer(keyRune('j'))
	if list.Cursor() != 1 {
		t.Fatalf("j cursor %d", list.Cursor())
	}
	list.Offer(keyRune(' '))
	if got := list.Checked(); len(got) != 0 {
		t.Fatalf("space toggle %v", got)
	}
	list.Offer(keyCode(daifuku.KeyEnter))
	if got := list.Checked(); len(got) != 1 || got[0] != "bravo" {
		t.Fatalf("enter toggle %v", got)
	}
	list.Offer(keyRune('a'))
	if len(list.Checked()) != 5 {
		t.Fatalf("toggle all %v", list.Checked())
	}
	list.Offer(keyRune('n'))
	if len(list.Checked()) != 0 {
		t.Fatalf("select none %v", list.Checked())
	}
	list.Offer(keyCode(daifuku.KeyEnd))
	if list.Cursor() != 4 {
		t.Fatalf("end %d", list.Cursor())
	}
	list.Draw()
	if !strings.Contains(planeText(p), "echo") {
		t.Fatalf("scrolled\n%s", planeText(p))
	}
	list.Offer(keyCode(daifuku.KeyHome))
	list.Offer(keyCode(daifuku.KeyPgDown))
	if list.Cursor() != 3 {
		t.Fatalf("pgdn %d", list.Cursor())
	}
	list.Offer(keyRune('k'))
	if list.Cursor() != 2 {
		t.Fatalf("k %d", list.Cursor())
	}
	list.Offer(keyCode(daifuku.KeyUp))
	list.Offer(keyCode(daifuku.KeyDown))
	list.Offer(keyCode(daifuku.KeyPgUp))
}

func TestCheckListMouseAndResize(t *testing.T) {
	_, p, _ := openUI(t, 20, 3, false)
	list, err := NewCheckList(p, CheckListOptions{Items: sampleChecks(), Focused: true})
	if err != nil {
		t.Fatal(err)
	}
	list.Draw()
	if list.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse without tracking")
	}

	_, p, _ = openUI(t, 20, 3, true)
	list, err = NewCheckList(p, CheckListOptions{Items: sampleChecks(), Focused: true})
	if err != nil {
		t.Fatal(err)
	}
	list.Draw()
	if !list.Offer(mouseAt(2, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if got := list.Checked(); len(got) != 2 {
		t.Fatalf("click checked %v", got)
	}
	if !list.Offer(mouseAt(2, 0, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	if list.Cursor() != 1 {
		t.Fatalf("wheel cursor %d", list.Cursor())
	}
	p.Resize(20, 5)
	list.Draw()
	if !strings.Contains(planeText(p), "echo") {
		t.Fatalf("resize shows more\n%s", planeText(p))
	}
}
