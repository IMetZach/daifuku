package widgets

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func sampleSelector() SelectorOptions {
	return SelectorOptions{
		Title:      "Fruit",
		Secondary:  "pick one",
		Footer:     "arrows move",
		MaxDisplay: 3,
		Items: []SelectorItem{
			{Option: "Apple", Desc: "red"},
			{Option: "Berry", Desc: "blue"},
			{Option: "Cherry", Desc: "tart"},
			{Option: "Date", Desc: "sweet"},
			{Option: "Elder", Desc: "dark"},
		},
	}
}

func TestSelectorKeyboardAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 32, 12, false)
	s, err := NewSelector(p, sampleSelector())
	if err != nil {
		t.Fatal(err)
	}
	s.Draw()
	flushContains(t, scr, out, "Fruit")
	text := planeText(p)
	if !strings.Contains(text, "Apple") || !strings.Contains(text, "pick one") || !strings.Contains(text, "arrows move") {
		t.Fatalf("frame %q", text)
	}
	if !strings.Contains(text, "red") {
		t.Fatalf("desc %q", text)
	}
	got, ok := s.Selected()
	if !ok || got.Option != "Apple" {
		t.Fatalf("selected %+v", got)
	}
	s.Next()
	if got, _ = s.Selected(); got.Option != "Berry" {
		t.Fatalf("next %s", got.Option)
	}
	s.Offer(keyCode(daifuku.KeyPgDown))
	if got, _ = s.Selected(); got.Option != "Elder" {
		t.Fatalf("page %s", got.Option)
	}
	s.Offer(keyCode(daifuku.KeyHome))
	if got, _ = s.Selected(); got.Option != "Apple" {
		t.Fatalf("home %s", got.Option)
	}
	s.Offer(keyCode(daifuku.KeyEnd))
	s.Draw()
	flushContains(t, scr, out, "Elder")
	if strings.Contains(planeText(p), "Apple") {
		t.Fatalf("scrolled list still shows Apple\n%s", planeText(p))
	}
	if s.Offer(keyRune('x', 0)) {
		t.Fatal("letter consumed")
	}
	if !s.Delete("Date") {
		t.Fatal("delete")
	}
	s.Add(SelectorItem{Option: "Fig"})
	s.Offer(keyCode(daifuku.KeyEnd))
	if got, _ = s.Selected(); got.Option != "Fig" {
		t.Fatalf("fig %s", got.Option)
	}
}

func TestSelectorEmpty(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 8, false)
	s, err := NewSelector(p, SelectorOptions{Title: "None"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Next(); ok {
		t.Fatal("empty next")
	}
	if !s.Offer(keyCode(daifuku.KeyDown)) {
		t.Fatal("down should still be consumed")
	}
	s.Draw()
	if !strings.Contains(planeText(p), "None") {
		t.Fatal(planeText(p))
	}
	if _, err := NewSelector(nil, SelectorOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
}

func TestSelectorMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 24, 10, true)
	s, err := NewSelector(p, sampleSelector())
	if err != nil {
		t.Fatal(err)
	}
	s.Draw()
	// Inner items start under the border and the secondary line.
	if !s.Offer(mouseAt(2, 3, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	got, _ := s.Selected()
	if got.Option != "Berry" {
		t.Fatalf("click selected %s", got.Option)
	}
	if !s.Offer(mouseAt(2, 3, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	if got, _ = s.Selected(); got.Option != "Cherry" {
		t.Fatalf("wheel %s", got.Option)
	}
	// Drive to the end so the up arrow is drawn, then click it.
	s.Offer(keyCode(daifuku.KeyEnd))
	s.Draw()
	if !strings.Contains(planeText(p), "▲") {
		t.Fatalf("missing up arrow\n%s", planeText(p))
	}
	itemY, _, _, _ := s.metrics()
	if !s.Offer(mouseAt(23, itemY, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("up arrow")
	}
	if got, _ = s.Selected(); got.Option != "Date" {
		t.Fatalf("arrow %s", got.Option)
	}
}

func TestSelectorSetItemsKeepsSelectionAndScroll(t *testing.T) {
	_, p, _ := openWidgets(t, 32, 12, false)
	s, err := NewSelector(p, sampleSelector())
	if err != nil {
		t.Fatal(err)
	}
	s.Offer(keyCode(daifuku.KeyEnd))
	s.Draw()
	if got, _ := s.Selected(); got.Option != "Elder" {
		t.Fatalf("end %s", got.Option)
	}
	top := s.top
	if top == 0 {
		t.Fatal("expected a scrolled view")
	}
	s.SetItems([]SelectorItem{
		{Option: "Cherry", Desc: "tart"},
		{Option: "Date", Desc: "sweet"},
		{Option: "Elder", Desc: "dark"},
		{Option: "Fig", Desc: "soft"},
	})
	got, ok := s.Selected()
	if !ok || got.Option != "Elder" {
		t.Fatalf("kept selection %+v", got)
	}
	if s.top == 0 {
		t.Fatalf("scroll reset to 0, was %d", top)
	}
	s.Draw()
	if strings.Contains(planeText(p), "Apple") {
		t.Fatalf("filtered list still shows Apple\n%s", planeText(p))
	}

	s.SetItems([]SelectorItem{
		{Option: "Apple"},
		{Option: "Berry"},
	})
	got, ok = s.Selected()
	if !ok || got.Option != "Berry" {
		t.Fatalf("clamped selection %+v", got)
	}

	s.SetItems(nil)
	if _, ok := s.Selected(); ok {
		t.Fatal("empty items")
	}
	s.SetItems([]SelectorItem{{Option: "Cherry"}, {Option: "Date"}})
	if got, _ = s.Selected(); got.Option != "Cherry" {
		t.Fatalf("first after empty %s", got.Option)
	}

	var nilSel *Selector
	nilSel.SetItems([]SelectorItem{{Option: "x"}})
}

func TestSelectorHideBoxUsesFullArea(t *testing.T) {
	base := sampleSelector()
	base.MaxDisplay = 0

	_, boxedPlane, _ := openWidgets(t, 24, 10, false)
	boxed, err := NewSelector(boxedPlane, base)
	if err != nil {
		t.Fatal(err)
	}
	boxed.Draw()
	boxedText := planeText(boxedPlane)
	if !strings.Contains(boxedText, "┌") || !strings.Contains(boxedText, "┘") {
		t.Fatalf("default selector is not boxed\n%s", boxedText)
	}
	_, boxedRows, boxedX, boxedW := boxed.metrics()

	_, p, _ := openWidgets(t, 24, 10, false)
	opts := base
	opts.HideBox = true
	s, err := NewSelector(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	s.Draw()
	text := planeText(p)
	if strings.Contains(text, "┌") || strings.Contains(text, "┐") || strings.Contains(text, "└") || strings.Contains(text, "┘") {
		t.Fatalf("HideBox still drew a frame\n%s", text)
	}
	if !strings.Contains(text, "Fruit") || !strings.Contains(text, "Apple") || !strings.Contains(text, "pick one") {
		t.Fatalf("HideBox content %q", text)
	}
	itemY, rows, x, iw := s.metrics()
	if x != 0 || iw != 24 {
		t.Fatalf("HideBox inner x=%d w=%d", x, iw)
	}
	if boxedX != 1 || boxedW != 22 {
		t.Fatalf("boxed inner x=%d w=%d", boxedX, boxedW)
	}
	if rows <= boxedRows {
		t.Fatalf("HideBox rows %d boxed rows %d", rows, boxedRows)
	}
	if itemY < 1 {
		t.Fatalf("title and secondary should still occupy rows, itemY=%d", itemY)
	}
	row := planeRow(p, itemY)
	if !strings.Contains(row, "Apple") {
		t.Fatalf("first item row %q", row)
	}
	if cell, ok := p.Cell(0, itemY); !ok || cell.Rune != 'A' {
		t.Fatalf("item should start at column 0, cell %+v ok=%v", cell, ok)
	}

	_, mousePlane, _ := openWidgets(t, 24, 10, true)
	clicker, err := NewSelector(mousePlane, opts)
	if err != nil {
		t.Fatal(err)
	}
	clicker.Draw()
	clickY, _, _, _ := clicker.metrics()
	if !clicker.Offer(mouseAt(0, clickY+1, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("HideBox click")
	}
	got, _ := clicker.Selected()
	if got.Option != "Berry" {
		t.Fatalf("HideBox click selected %s", got.Option)
	}

	_, quiet, _ := openWidgets(t, 24, 10, false)
	quietSel, err := NewSelector(quiet, opts)
	if err != nil {
		t.Fatal(err)
	}
	quietSel.Draw()
	if quietSel.Offer(mouseAt(0, clickY+1, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
}

func TestSelectorScrollArrowsLeaveItemText(t *testing.T) {
	items := []SelectorItem{
		{Option: "Apple", Desc: "crimson"},
		{Option: "Berry", Desc: "indigo"},
		{Option: "Cherry", Desc: "scarlet"},
		{Option: "Date", Desc: "amber"},
		{Option: "Elder", Desc: "violet"},
	}

	_, boxedPlane, _ := openWidgets(t, 24, 8, false)
	boxed, err := NewSelector(boxedPlane, SelectorOptions{
		Title:      "Fruit",
		MaxDisplay: 3,
		Items:      items,
	})
	if err != nil {
		t.Fatal(err)
	}
	boxed.Draw()
	itemY, rows, x, iw := boxed.metrics()
	if !boxed.boxed() {
		t.Fatal("expected a boxed selector")
	}
	if len(items) <= rows {
		t.Fatalf("boxed list should scroll, rows=%d", rows)
	}
	// Inner text still reaches the last inner column; arrows sit on the frame.
	innerLast := x + iw - 1
	if cell, ok := boxedPlane.Cell(innerLast, itemY); !ok || cell.Rune == '▼' {
		t.Fatalf("boxed inner last column %+v ok=%v", cell, ok)
	}
	if cell, ok := boxedPlane.Cell(23, itemY+rows-1); !ok || cell.Rune != '▼' {
		t.Fatalf("boxed down arrow %+v ok=%v\n%s", cell, ok, planeText(boxedPlane))
	}
	if !strings.Contains(planeRow(boxedPlane, itemY), "crimson") {
		t.Fatalf("boxed desc %q", planeRow(boxedPlane, itemY))
	}

	_, p, _ := openWidgets(t, 20, 6, true)
	s, err := NewSelector(p, SelectorOptions{
		Title:      "Fruit",
		HideBox:    true,
		MaxDisplay: 3,
		Items:      items,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.Draw()
	itemY, rows, _, iw = s.metrics()
	if iw != 20 {
		t.Fatalf("HideBox metrics width %d", iw)
	}
	if len(items) <= rows {
		t.Fatalf("HideBox list should scroll, rows=%d", rows)
	}
	first := planeRow(p, itemY)
	if !strings.Contains(first, "crimson") {
		t.Fatalf("HideBox desc covered or truncated away: %q", first)
	}
	last, ok := p.Cell(19, itemY+rows-1)
	if !ok || last.Rune != '▼' {
		t.Fatalf("HideBox down arrow %+v ok=%v\n%s", last, ok, planeText(p))
	}
	descEnd, ok := p.Cell(18, itemY)
	if !ok || descEnd.Rune != 'n' {
		t.Fatalf("description should end before the gutter, cell %+v ok=%v row %q", descEnd, ok, first)
	}
	gutter, ok := p.Cell(19, itemY)
	if !ok || gutter.Rune == 'n' {
		t.Fatalf("gutter still holds description text %+v ok=%v", gutter, ok)
	}

	s.Offer(keyCode(daifuku.KeyEnd))
	s.Draw()
	up, ok := p.Cell(19, itemY)
	if !ok || up.Rune != '▲' {
		t.Fatalf("HideBox up arrow %+v ok=%v\n%s", up, ok, planeText(p))
	}
	if !strings.Contains(planeText(p), "violet") {
		t.Fatalf("scrolled HideBox lost last description\n%s", planeText(p))
	}
	lastDesc := planeRow(p, itemY+rows-1)
	if !strings.Contains(lastDesc, "violet") {
		t.Fatalf("last visible desc %q", lastDesc)
	}

	if !s.Offer(mouseAt(19, itemY, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("HideBox up arrow click")
	}
	if got, _ := s.Selected(); got.Option != "Date" {
		t.Fatalf("arrow selected %s", got.Option)
	}

	_, fit, _ := openWidgets(t, 20, 8, false)
	short, err := NewSelector(fit, SelectorOptions{
		HideBox: true,
		Items:   items[:2],
	})
	if err != nil {
		t.Fatal(err)
	}
	short.Draw()
	fitY, fitRows, _, _ := short.metrics()
	if len(items[:2]) > fitRows {
		t.Fatal("short list should not scroll")
	}
	fitRow := planeRow(fit, fitY)
	if !strings.Contains(fitRow, "crimson") {
		t.Fatalf("non-scrolling HideBox desc %q", fitRow)
	}
	end, ok := fit.Cell(19, fitY)
	if !ok || end.Rune != 'n' {
		t.Fatalf("non-scrolling HideBox should use the last column, cell %+v ok=%v row %q", end, ok, fitRow)
	}
}

func TestSelectorIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 24, 10, false)
	s, err := NewSelector(p, sampleSelector())
	if err != nil {
		t.Fatal(err)
	}
	s.Draw()
	if s.Offer(mouseAt(2, 3, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	if got, _ := s.Selected(); got.Option != "Apple" {
		t.Fatalf("selection changed to %s", got.Option)
	}
}
