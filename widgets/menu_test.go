package widgets

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func sampleMenu() MenuOptions {
	save := daifuku.Key{Code: daifuku.KeyRune, Rune: 's'}
	return MenuOptions{
		Sections: []MenuSection{
			{Label: "File", Items: []MenuItem{
				{Label: "Open"},
				{Label: "Save", Shortcut: save},
				{Separator: true},
				{Label: "Quit", Disabled: true},
			}},
			{Label: "Edit", Items: []MenuItem{
				{Label: "Copy"},
				{Label: "Paste"},
			}},
		},
	}
}

func TestMenuNilAndEmpty(t *testing.T) {
	if _, err := NewMenu(nil, sampleMenu()); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
	_, p, _ := openWidgets(t, 40, 10, false)
	if _, err := NewMenu(p, MenuOptions{}); err != ErrEmpty {
		t.Fatalf("empty: %v", err)
	}
}

func TestMenuKeyboardAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 40, 10, false)
	m, err := NewMenu(p, sampleMenu())
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	flushContains(t, scr, out, "File")
	if !strings.Contains(planeRow(p, 0), "File") || !strings.Contains(planeRow(p, 0), "Edit") {
		t.Fatalf("bar %q", planeRow(p, 0))
	}
	if _, _, ok := m.Selected(); ok {
		t.Fatal("rolled up reported a selection")
	}
	consumed, chosen := m.Offer(keyCode(daifuku.KeyDown))
	if !consumed || chosen || m.Section() != 0 {
		t.Fatalf("unroll consumed %v chosen %v section %d", consumed, chosen, m.Section())
	}
	m.Draw()
	flushContains(t, scr, out, "Open")
	text := planeText(p)
	if !strings.Contains(text, "Open") || !strings.Contains(text, "Save") || !strings.Contains(text, "s") {
		t.Fatalf("dropdown %q", text)
	}
	sec, item, ok := m.Selected()
	if !ok || sec != "File" || item != "Open" {
		t.Fatalf("selected %s %s %v", sec, item, ok)
	}
	m.Offer(keyCode(daifuku.KeyDown))
	if _, item, _ = m.Selected(); item != "Save" {
		t.Fatalf("down landed on %s", item)
	}
	// The separator and the disabled Quit are skipped.
	m.Offer(keyCode(daifuku.KeyDown))
	if _, item, _ = m.Selected(); item != "Open" {
		t.Fatalf("wrap landed on %s", item)
	}
	consumed, chosen = m.Offer(keyCode(daifuku.KeyEnter))
	if consumed || chosen {
		t.Fatal("enter should be left for the application")
	}
	consumed, chosen = m.Offer(keyRune('s', 0))
	if !consumed || !chosen {
		t.Fatal("shortcut")
	}
	if _, item, ok = m.Selected(); !ok || item != "Save" {
		t.Fatalf("shortcut selected %s", item)
	}
	m.Offer(keyCode(daifuku.KeyRight))
	if m.Section() != 1 {
		t.Fatalf("section %d", m.Section())
	}
	if _, item, _ = m.Selected(); item != "Copy" {
		t.Fatalf("edit %s", item)
	}
	m.Offer(keyCode(daifuku.KeyEscape))
	if m.Section() != -1 {
		t.Fatal("escape did not roll up")
	}
	if c, _ := m.Offer(keyCode(daifuku.KeyUp)); c {
		t.Fatal("up on a rolled menu should not be consumed")
	}
}

func TestMenuDisableAndBottom(t *testing.T) {
	_, p, _ := openWidgets(t, 30, 8, false)
	opts := sampleMenu()
	opts.Bottom = true
	m, err := NewMenu(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	m.Unroll(0)
	if !m.SetEnabled(0, 0, false) {
		t.Fatal("disable")
	}
	if _, item, ok := m.Selected(); !ok || item != "Save" {
		t.Fatalf("after disable %s %v", item, ok)
	}
	m.Draw()
	_, h := p.Size()
	if !strings.Contains(planeRow(p, h-1), "File") {
		t.Fatalf("bottom bar %q", planeRow(p, h-1))
	}
	if strings.Contains(planeRow(p, 0), "File") {
		t.Fatal("bar stayed on the top row")
	}
	if strings.TrimSpace(planeText(p)) == "" {
		t.Fatal("dropdown missing")
	}
}

func TestMenuMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 40, 10, true)
	m, err := NewMenu(p, sampleMenu())
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	// " File " starts at column 0.
	consumed, chosen := m.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress))
	if !consumed || chosen || m.Section() != 0 {
		t.Fatalf("click header consumed %v chosen %v section %d", consumed, chosen, m.Section())
	}
	m.Draw()
	consumed, chosen = m.Offer(mouseAt(1, 2, daifuku.ButtonLeft, daifuku.MousePress))
	if !consumed || !chosen {
		t.Fatal("click item")
	}
	if _, item, _ := m.Selected(); item != "Save" {
		t.Fatalf("clicked %s", item)
	}
	m.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress))
	if m.Section() != -1 {
		t.Fatal("second header click should roll up")
	}
}

func TestMenuIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 40, 8, false)
	m, err := NewMenu(p, sampleMenu())
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	consumed, _ := m.Offer(mouseAt(1, 0, daifuku.ButtonLeft, daifuku.MousePress))
	if consumed || m.Section() != -1 {
		t.Fatal("mouse was handled without WithMouse")
	}
}

func TestMenuHideWhenRolled(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 5, false)
	opts := sampleMenu()
	opts.HideWhenRolled = true
	m, err := NewMenu(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	if strings.TrimSpace(planeText(p)) != "" {
		t.Fatalf("hidden menu drew %q", planeText(p))
	}
	m.Unroll(1)
	m.Draw()
	if !strings.Contains(planeText(p), "Edit") || !strings.Contains(planeText(p), "Paste") {
		t.Fatalf("unrolled hidden menu %q", planeText(p))
	}
}

func TestMenuOffsetPlane(t *testing.T) {
	scr, _, _ := openWidgets(t, 40, 12, true)
	p := scr.NewPlane(5, 2, 30, 8)
	m, err := NewMenu(p, sampleMenu())
	if err != nil {
		t.Fatal(err)
	}
	m.Draw()
	// Screen column 6 is local column 1, on the File header.
	consumed, _ := m.Offer(mouseAt(6, 2, daifuku.ButtonLeft, daifuku.MousePress))
	if !consumed || m.Section() != 0 {
		t.Fatalf("offset click consumed %v section %d", consumed, m.Section())
	}
}
