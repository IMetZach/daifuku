package ui

import (
	"strings"
	"testing"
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
	modal.Hide()
	if modal.Visible() || modal.Plane() != nil {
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
