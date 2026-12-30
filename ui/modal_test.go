package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestModalNil(t *testing.T) {
	if _, err := NewModal(nil, ModalOptions{}); err != ErrNilScreen {
		t.Fatalf("nil screen: %v", err)
	}
}

func TestModalShowHideReuseAndDraw(t *testing.T) {
	scr, _, _ := openUI(t, 40, 12, false)
	modal, err := NewModal(scr, ModalOptions{Title: "Confirm", Width: 20, Height: 8})
	if err != nil {
		t.Fatal(err)
	}
	if modal.Visible() || modal.Plane() != nil {
		t.Fatal("starts hidden")
	}
	modal.Draw()
	if modal.Plane() != nil {
		t.Fatal("draw created a plane")
	}
	modal.Show()
	if !modal.Visible() || modal.Plane() == nil {
		t.Fatal("show")
	}
	first := modal.Plane()
	modal.Show()
	if modal.Plane() != first {
		t.Fatal("show recreated a mounted plane")
	}
	for i := 0; i < 8; i++ {
		modal.Draw()
	}
	if modal.Plane() != first {
		t.Fatal("draw created a new plane")
	}
	modal.Draw()
	if !strings.Contains(planeText(modal.Plane()), "Confirm") {
		t.Fatalf("title\n%s", planeText(modal.Plane()))
	}
	x, y := first.Origin()
	if x != 10 || y != 2 {
		t.Fatalf("centered at %d,%d", x, y)
	}
	in := modal.InnerRect()
	if in.W != 18 || in.H != 6 {
		t.Fatalf("inner %+v", in)
	}
	if modal.Content() == nil {
		t.Fatal("show should mount a content plane")
	}
	modal.Hide()
	if modal.Visible() || modal.Plane() != nil || modal.Content() != nil {
		t.Fatal("hide")
	}
	if _, ok := first.Cell(0, 0); ok {
		t.Fatal("hidden plane still readable")
	}
	probe := scr.NewPlane(0, 0, 1, 1)
	if probe.Z() > 2 {
		t.Fatalf("ghost plane z=%d", probe.Z())
	}
	probe.Close()
}

func TestModalPlaceAndResize(t *testing.T) {
	scr, _, _ := openUI(t, 40, 12, false)
	modal, err := NewModal(scr, ModalOptions{Title: "Pane", Width: 10, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	modal.Place(2, 3)
	modal.Show()
	p := modal.Plane()
	x, y := p.Origin()
	if x != 2 || y != 3 {
		t.Fatalf("placed at %d,%d", x, y)
	}
	old := p
	modal.ResizeTo(20, 8)
	if _, ok := old.Cell(0, 0); ok {
		t.Fatal("resize left the previous plane open")
	}
	if !modal.Visible() {
		t.Fatal("resize hid the modal")
	}
	nw, nh := modal.Plane().Size()
	if nw != 10 || nh != 4 {
		t.Fatalf("size %dx%d", nw, nh)
	}
	modal.Center()
	cx, cy := modal.Plane().Origin()
	if cx != 15 || cy != 4 {
		t.Fatalf("recentered at %d,%d", cx, cy)
	}
	modal.Hide()
	modal.ResizeTo(80, 24)
	if modal.Visible() {
		t.Fatal("hidden resize showed the modal")
	}
	for i := 0; i < 6; i++ {
		modal.Show()
		modal.Draw()
		modal.ResizeTo(30+i, 10+i)
		modal.Hide()
	}
	probe := scr.NewPlane(0, 0, 1, 1)
	if probe.Z() > 2 {
		t.Fatalf("resize leaked planes z=%d", probe.Z())
	}
	probe.Close()
}

func TestModalResizeKeepsScreenSize(t *testing.T) {
	scr, _, _ := openUI(t, 30, 10, false)
	modal, err := NewModal(scr, ModalOptions{Title: "Fit", Width: 12, Height: 6})
	if err != nil {
		t.Fatal(err)
	}
	modal.Show()
	modal.Resize()
	w, h := scr.Size()
	if w != 30 || h != 10 {
		t.Fatalf("screen %dx%d", w, h)
	}
	x, y := modal.Plane().Origin()
	if x != 9 || y != 2 {
		t.Fatalf("center %d,%d", x, y)
	}
	modal.Close()
}

func TestModalThemedDraw(t *testing.T) {
	scr, _, _ := openUI(t, 40, 12, false)
	fill := daifuku.Style{}.WithBG(daifuku.Indexed(daifuku.Blue))
	border := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Red)).WithAttr(daifuku.Bold)
	title := daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Yellow)).WithAttr(daifuku.Bold | daifuku.Reverse)
	modal, err := NewModal(scr, ModalOptions{
		Title:  "Theme",
		Width:  20,
		Height: 8,
		Panel: PanelOptions{
			Fill:        fill,
			FocusBorder: border,
			FocusTitle:  title,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	modal.Show()
	modal.Draw()
	p := modal.Plane()
	corner, ok := p.Cell(0, 0)
	if !ok || corner.Rune != '┌' {
		t.Fatalf("corner %+v", corner)
	}
	if corner.Style.FG != border.FG {
		t.Fatalf("border fg %+v", corner.Style)
	}
	inner, ok := p.Cell(1, 1)
	if !ok || inner.Style.BG != fill.BG {
		t.Fatalf("fill %+v", inner)
	}
	if !strings.Contains(planeText(p), "Theme") {
		t.Fatalf("title\n%s", planeText(p))
	}

	plain, err := NewModal(scr, ModalOptions{Title: "Plain", Width: 16, Height: 6})
	if err != nil {
		t.Fatal(err)
	}
	plain.Show()
	plain.Draw()
	def, _ := plain.Plane().Cell(0, 0)
	if def.Style.Attr&daifuku.Bold == 0 {
		t.Fatal("default focused border should stay bold")
	}
	plain.Hide()
	modal.Hide()
}

func TestModalContentPlaneLifecycle(t *testing.T) {
	scr, _, _ := openUI(t, 40, 12, false)
	modal, err := NewModal(scr, ModalOptions{Title: "Body", Width: 20, Height: 8})
	if err != nil {
		t.Fatal(err)
	}
	if modal.Content() != nil {
		t.Fatal("hidden content")
	}
	modal.Show()
	content := modal.Content()
	if content == nil {
		t.Fatal("content")
	}
	in := modal.InnerRect()
	cw, ch := content.Size()
	if cw != in.W || ch != in.H {
		t.Fatalf("content %dx%d inner %+v", cw, ch, in)
	}
	ox, oy := content.Origin()
	if ox != in.X || oy != in.Y {
		t.Fatalf("content origin %d,%d inner %+v", ox, oy, in)
	}
	modal.Show()
	if modal.Content() != content {
		t.Fatal("show replaced a mounted content plane")
	}
	modal.Draw()
	content.SetString(0, 0, "XXXXXXXXXXXXXXXXXXXX", daifuku.Style{})
	if cellRune(modal.Plane(), 0, 1) != '│' || cellRune(modal.Plane(), 19, 1) != '│' {
		t.Fatalf("content painted over the frame\n%s", planeText(modal.Plane()))
	}
	if !strings.Contains(planeText(content), "XXXX") {
		t.Fatalf("content text\n%s", planeText(content))
	}

	// Existing callers still draw on the overlay inside InnerRect.
	modal.Plane().SetString(in.X, in.Y+1, "legacy", daifuku.Style{})
	if !strings.Contains(planeRow(modal.Plane(), in.Y+1), "legacy") {
		t.Fatalf("overlay inner draw\n%s", planeText(modal.Plane()))
	}

	oldOverlay := modal.Plane()
	oldContent := content
	modal.ResizeTo(20, 8)
	if _, ok := oldOverlay.Cell(0, 0); ok {
		t.Fatal("resize left the overlay open")
	}
	if _, ok := oldContent.Cell(0, 0); ok {
		t.Fatal("resize left the content plane open")
	}
	if modal.Content() == nil || modal.Content() == oldContent {
		t.Fatal("resize should remount content")
	}
	nw, nh := modal.Content().Size()
	in = modal.InnerRect()
	if nw != in.W || nh != in.H {
		t.Fatalf("resized content %dx%d inner %+v", nw, nh, in)
	}
	modal.Hide()
	if modal.Content() != nil {
		t.Fatal("hide content")
	}
	modal.Show()
	if modal.Content() == nil {
		t.Fatal("reshow content")
	}
	modal.Hide()
	probe := scr.NewPlane(0, 0, 1, 1)
	if probe.Z() > 2 {
		t.Fatalf("content plane leaked z=%d", probe.Z())
	}
	probe.Close()
}

func TestModalSetPanelUpdatesContent(t *testing.T) {
	scr, _, _ := openUI(t, 40, 12, false)
	modal, err := NewModal(scr, ModalOptions{Title: "Box", Width: 12, Height: 6})
	if err != nil {
		t.Fatal(err)
	}
	modal.Show()
	first := modal.Content()
	modal.SetPanel(PanelOptions{Border: BorderNone})
	if modal.InnerRect() != (Rect{W: 12, H: 6}) {
		t.Fatalf("borderless inner %+v", modal.InnerRect())
	}
	if modal.Content() != first {
		t.Fatal("SetPanel remounted a live content plane")
	}
	w, h := modal.Content().Size()
	if w != 12 || h != 6 {
		t.Fatalf("borderless content %dx%d", w, h)
	}
	modal.Hide()
}
