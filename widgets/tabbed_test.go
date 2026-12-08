package widgets

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func tabBody(tab *Tab, p *daifuku.Plane) {
	p.SetString(0, 0, tab.Name()+" body", daifuku.Style{})
}

func TestTabbedKeyboardAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 40, 8, false)
	tb, err := NewTabbed(p, TabbedOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tb.Close)
	a := tb.Add("Alpha", nil, tabBody)
	b := tb.Add("Beta", "two", tabBody)
	if tb.Selected() != a || b.Data() != "two" {
		t.Fatal("initial selection")
	}
	tb.Draw()
	flushContains(t, scr, out, "Alpha")
	flushContains(t, scr, out, "body")
	body := tb.Content()
	if !strings.Contains(planeRow(body, 0), "Alpha body") {
		t.Fatalf("content %q", planeRow(body, 0))
	}
	if !strings.Contains(planeRow(p, 0), "Alpha") || !strings.Contains(planeRow(p, 0), "Beta") {
		t.Fatalf("headers %q", planeRow(p, 0))
	}
	tb.Offer(keyCode(daifuku.KeyRight))
	tb.Draw()
	flushContains(t, scr, out, "body")
	if !strings.Contains(planeRow(tb.Content(), 0), "Beta body") {
		t.Fatalf("content %q", planeRow(tb.Content(), 0))
	}
	tb.Offer(keyRune('1', 0))
	if tb.Selected() != a {
		t.Fatal("digit")
	}
	tb.Offer(keyCode(daifuku.KeyEnd))
	if tb.Selected() != b {
		t.Fatal("end")
	}
	tb.Delete(a)
	if tb.Selected() != b {
		t.Fatal("delete")
	}
	tb.Draw()
	if strings.Contains(planeRow(p, 0), "Alpha") {
		t.Fatalf("deleted header remained %q", planeRow(p, 0))
	}
}

func TestTabbedBottomAndScroll(t *testing.T) {
	_, p, _ := openWidgets(t, 24, 6, false)
	tb, err := NewTabbed(p, TabbedOptions{Bottom: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tb.Close)
	var last *Tab
	for i := 0; i < 8; i++ {
		last = tb.Add("T"+string(rune('A'+i))+"xx", nil, tabBody)
	}
	if !tb.Select(last) {
		t.Fatal("select")
	}
	tb.Draw()
	_, h := p.Size()
	row := planeRow(p, h-1)
	if !strings.Contains(row, last.Name()) {
		t.Fatalf("selected header clipped off %q", row)
	}
	if strings.Contains(planeRow(p, 0), last.Name()) {
		t.Fatal("bottom bar drawn on the top row")
	}
}

func TestTabbedMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 30, 6, true)
	tb, err := NewTabbed(p, TabbedOptions{Separator: "|"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tb.Close)
	tb.Add("Alpha", nil, tabBody)
	beta := tb.Add("Beta", nil, tabBody)
	tb.Draw()
	// "Alpha|Beta" — Beta starts after Alpha and the separator.
	betaX := daifuku.StringWidth("Alpha|")
	if !tb.Offer(mouseAt(betaX, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if tb.Selected() != beta {
		t.Fatal("click did not select Beta")
	}
	if !tb.Offer(mouseAt(betaX, 0, daifuku.ButtonWheelUp, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	if tb.Selected().Name() != "Alpha" {
		t.Fatalf("wheel %s", tb.Selected().Name())
	}
}

func TestTabbedIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 30, 6, false)
	tb, err := NewTabbed(p, TabbedOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tb.Close)
	a := tb.Add("Alpha", nil, tabBody)
	tb.Add("Beta", nil, tabBody)
	tb.Draw()
	if tb.Offer(mouseAt(10, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	if tb.Selected() != a {
		t.Fatal("selection changed")
	}
}

func TestTabbedNil(t *testing.T) {
	if _, err := NewTabbed(nil, TabbedOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
}
