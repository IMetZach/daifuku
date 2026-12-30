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

func TestBarGettersAndRebuild(t *testing.T) {
	_, p, _ := openUI(t, 40, 1, false)
	style := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.White)).WithBG(daifuku.Indexed(daifuku.Blue))
	activeSt := daifuku.Style{}.WithAttr(daifuku.Bold)
	disabled := daifuku.Style{}.WithAttr(daifuku.Dim)
	bar, err := NewBar(p, BarOptions{
		Left:     "left",
		Middle:   "mid",
		Right:    "right",
		Items:    []BarItem{{Label: "File"}, {Label: "Edit"}, {Label: "Help", Disabled: true}},
		Active:   1,
		Style:    style,
		ActiveSt: activeSt,
		Disabled: disabled,
	})
	if err != nil {
		t.Fatal(err)
	}
	if bar.Left() != "left" || bar.Middle() != "mid" || bar.Right() != "right" {
		t.Fatalf("segments %q %q %q", bar.Left(), bar.Middle(), bar.Right())
	}
	if bar.Active() != 1 {
		t.Fatalf("active %d", bar.Active())
	}
	if bar.Style() != style || bar.ActiveSt() != activeSt || bar.Disabled() != disabled {
		t.Fatal("styles")
	}
	items := bar.Items()
	if len(items) != 3 || items[0].Label != "File" || !items[2].Disabled {
		t.Fatalf("items %+v", items)
	}
	items[0].Label = "mutated"
	if bar.Items()[0].Label != "File" {
		t.Fatal("Items returned the live slice")
	}

	bar.SetLeft("L2")
	bar.SetMiddle("M2")
	bar.SetRight("R2")
	bar.SetItems([]BarItem{{Label: "View"}, {Label: "Go"}})
	bar.SetActive(1)
	if bar.Left() != "L2" || bar.Middle() != "M2" || bar.Right() != "R2" {
		t.Fatalf("set segments %q %q %q", bar.Left(), bar.Middle(), bar.Right())
	}
	if bar.Active() != 1 || len(bar.Items()) != 2 || bar.Items()[1].Label != "Go" {
		t.Fatalf("set items active=%d items=%+v", bar.Active(), bar.Items())
	}

	opts := bar.Options()
	if opts.Left != "L2" || opts.Middle != "M2" || opts.Right != "R2" || opts.Active != 1 {
		t.Fatalf("options %+v", opts)
	}
	if opts.Style != style || opts.ActiveSt != activeSt || opts.Disabled != disabled {
		t.Fatal("options styles")
	}
	opts.Items[0].Label = "changed"
	if bar.Items()[0].Label != "View" {
		t.Fatal("Options returned the live items")
	}

	if opts := bar.Options(); opts.HasChosen {
		t.Fatal("fresh Options reported a choice")
	}
	bar.Offer(keyCode(daifuku.KeyEnter))
	if got, ok := bar.Chosen(); !ok || got != 1 {
		t.Fatalf("chosen %d %v", got, ok)
	}
	if opts := bar.Options(); !opts.HasChosen || opts.Chosen != 1 {
		t.Fatalf("options chosen %+v", opts)
	}

	theme := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Black)).WithBG(daifuku.Indexed(daifuku.Cyan))
	opts = bar.Options()
	opts.Style = theme
	opts.ActiveSt = daifuku.Style{}.WithAttr(daifuku.Reverse)
	opts.Disabled = daifuku.Style{}.WithAttr(daifuku.Dim | daifuku.Reverse)
	rebuilt, err := NewBar(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	if rebuilt.Left() != bar.Left() || rebuilt.Middle() != bar.Middle() || rebuilt.Right() != bar.Right() {
		t.Fatal("rebuild segments")
	}
	if rebuilt.Active() != bar.Active() {
		t.Fatalf("rebuild active %d", rebuilt.Active())
	}
	if got, ok := rebuilt.Chosen(); !ok || got != 1 {
		t.Fatalf("rebuild chosen %d %v", got, ok)
	}
	got, want := rebuilt.Items(), bar.Items()
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("rebuild items %+v", got)
	}
	if rebuilt.Style() != theme {
		t.Fatal("rebuild theme")
	}

	var nilBar *Bar
	if nilBar.Left() != "" || nilBar.Middle() != "" || nilBar.Right() != "" {
		t.Fatal("nil segments")
	}
	if nilBar.Items() != nil || nilBar.Active() != 0 {
		t.Fatal("nil items")
	}
	if opts := nilBar.Options(); opts.Left != "" || opts.Items != nil || opts.Active != 0 || opts.HasChosen {
		t.Fatal("nil options")
	}
}

func TestBarOptionsRestoresChosen(t *testing.T) {
	_, p, _ := openUI(t, 40, 1, false)
	items := []BarItem{{Label: "File"}, {Label: "Edit"}, {Label: "Help"}}

	fresh, err := NewBar(p, BarOptions{Items: items, Chosen: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := fresh.Chosen(); ok {
		t.Fatal("Chosen without HasChosen should stay unset")
	}

	zero, err := NewBar(p, BarOptions{Items: items, HasChosen: true, Chosen: 0})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := zero.Chosen(); !ok || got != 0 {
		t.Fatalf("restore item 0: %d %v", got, ok)
	}

	bad, err := NewBar(p, BarOptions{Items: items, HasChosen: true, Chosen: 9})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bad.Chosen(); ok {
		t.Fatal("out-of-range Chosen should stay unset")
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
