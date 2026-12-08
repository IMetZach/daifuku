package widgets

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func sampleMulti() MultiSelectorOptions {
	return MultiSelectorOptions{
		Title:       "Toppings",
		Secondary:   "space toggles",
		Footer:      "any number",
		MaxSelected: 2,
		Items: []MultiItem{
			{Option: "Onion", Desc: "sharp"},
			{Option: "Olive", Desc: "salt"},
			{Option: "Pepper", Selected: true},
		},
	}
}

func TestMultiSelectorToggleAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 32, 12, false)
	m, err := NewMultiSelector(p, sampleMulti())
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	flushContains(t, scr, out, "Toppings")
	text := planeText(p)
	if !strings.Contains(text, "[x] Pepper") || !strings.Contains(text, "[ ] Onion") {
		t.Fatalf("checks\n%s", text)
	}
	if !m.Offer(keyRune(' ', 0)) {
		t.Fatal("space")
	}
	got := m.Selected()
	if len(got) != 2 || got[0].Option != "Onion" || got[1].Option != "Pepper" {
		t.Fatalf("selected %+v", got)
	}
	m.Offer(keyCode(daifuku.KeyDown))
	if !m.Offer(keyRune(' ', 0)) {
		t.Fatal("space should be consumed even when the cap refuses")
	}
	got = m.Selected()
	if len(got) != 2 || got[0].Option != "Onion" || got[1].Option != "Pepper" {
		t.Fatalf("cap held %+v", got)
	}
	cur, _ := m.Current()
	if cur.Option != "Olive" || cur.Selected {
		t.Fatalf("cursor %+v", cur)
	}
	m.Draw()
	flushContains(t, scr, out, "[ ] Olive")
	if m.Offer(keyRune('q', 0)) {
		t.Fatal("letter consumed")
	}
}

func TestMultiSelectorMaxOnCreate(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 8, false)
	m, err := NewMultiSelector(p, MultiSelectorOptions{
		MaxSelected: 1,
		Items: []MultiItem{
			{Option: "A", Selected: true},
			{Option: "B", Selected: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := m.Selected()
	if len(got) != 1 || got[0].Option != "A" {
		t.Fatalf("%+v", got)
	}
	m.Add(MultiItem{Option: "C", Selected: true})
	if items := m.Selected(); len(items) != 1 || items[0].Option != "A" {
		t.Fatalf("add %+v", items)
	}
	if _, err := NewMultiSelector(nil, MultiSelectorOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
}

func TestMultiSelectorMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 28, 10, true)
	m, err := NewMultiSelector(p, sampleMulti())
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	itemY, _, _, _ := m.metrics()
	if !m.Offer(mouseAt(2, itemY+1, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	got := m.Selected()
	if len(got) != 2 || got[0].Option != "Olive" {
		t.Fatalf("click %+v", got)
	}
	// Wheel moves without toggling.
	if !m.Offer(mouseAt(2, itemY, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	cur, _ := m.Current()
	if cur.Option != "Pepper" {
		t.Fatalf("wheel %s", cur.Option)
	}
	if len(m.Selected()) != 2 {
		t.Fatal("wheel toggled")
	}
}

func TestMultiSelectorIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 28, 10, false)
	m, err := NewMultiSelector(p, sampleMulti())
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	itemY, _, _, _ := m.metrics()
	if m.Offer(mouseAt(2, itemY, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	if len(m.Selected()) != 1 {
		t.Fatal("selection changed")
	}
}
