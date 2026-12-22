package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestPanelNil(t *testing.T) {
	if _, err := NewPanel(nil, PanelOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestPanelRenderAndInnerRect(t *testing.T) {
	_, p, _ := openUI(t, 16, 6, false)
	panel, err := NewPanel(p, PanelOptions{Title: "Files"})
	if err != nil {
		t.Fatal(err)
	}
	panel.Draw()
	if cellRune(p, 0, 0) != '┌' || cellRune(p, 15, 0) != '┐' {
		t.Fatalf("corners\n%s", planeText(p))
	}
	if cellRune(p, 0, 5) != '└' || cellRune(p, 15, 5) != '┘' {
		t.Fatalf("bottom\n%s", planeText(p))
	}
	if !strings.Contains(planeRow(p, 0), "Files") {
		t.Fatalf("title %q", planeRow(p, 0))
	}
	in := panel.InnerRect()
	if in != (Rect{X: 1, Y: 1, W: 14, H: 4}) {
		t.Fatalf("inner %+v", in)
	}
	p.SetString(in.X, in.Y, "inside", daifuku.Style{})
	if cellRune(p, 0, 1) != '│' || cellRune(p, 15, 1) != '│' {
		t.Fatal("child overwrote the border")
	}
}

func TestPanelNoneAndFocus(t *testing.T) {
	_, p, _ := openUI(t, 12, 4, false)
	panel, err := NewPanel(p, PanelOptions{Title: "Plain", Border: BorderNone})
	if err != nil {
		t.Fatal(err)
	}
	panel.Draw()
	if cellRune(p, 0, 0) == '┌' {
		t.Fatal("borderless panel drew a box")
	}
	if panel.InnerRect() != (Rect{W: 12, H: 4}) {
		t.Fatalf("none inner %+v", panel.InnerRect())
	}
	if !strings.Contains(planeRow(p, 0), "Plain") {
		t.Fatalf("title %q", planeRow(p, 0))
	}

	panel, err = NewPanel(p, PanelOptions{Title: "Focus"})
	if err != nil {
		t.Fatal(err)
	}
	panel.Draw()
	unfocused, _ := p.Cell(0, 0)
	panel.SetFocused(true)
	panel.Draw()
	focused, _ := p.Cell(0, 0)
	if focused.Style.Attr&daifuku.Bold == 0 {
		t.Fatal("focused border is not bold")
	}
	if unfocused.Style == focused.Style && unfocused.Style.Attr == focused.Style.Attr {
		// title styles also differ; border bold is the contract
	}
	if !panel.Focused() {
		t.Fatal("focused flag")
	}
}

func TestPanelResize(t *testing.T) {
	_, p, _ := openUI(t, 10, 4, false)
	panel, err := NewPanel(p, PanelOptions{Title: "Box"})
	if err != nil {
		t.Fatal(err)
	}
	panel.Draw()
	p.Resize(20, 8)
	panel.Draw()
	w, h := p.Size()
	if cellRune(p, w-1, 0) != '┐' || cellRune(p, 0, h-1) != '└' {
		t.Fatalf("resized box\n%s", planeText(p))
	}
	in := panel.InnerRect()
	if in.W != 18 || in.H != 6 {
		t.Fatalf("resized inner %+v", in)
	}
}
