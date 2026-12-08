package widgets

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func sampleTree() []*TreeNode {
	return []*TreeNode{{
		Text: "Fruits",
		Children: []*TreeNode{
			{Text: "Apple"},
			{Text: "Apricot"},
			{Text: "Banana"},
		},
	}, {
		Text: "Greens",
		Children: []*TreeNode{
			{Text: "Kale"},
		},
	}}
}

func TestTreeExpandSearchAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 24, 10, false)
	roots := sampleTree()
	tr, err := NewTree(p, TreeOptions{Roots: roots})
	if err != nil {
		t.Fatal(err)
	}
	tr.Draw()
	flushContains(t, scr, out, "Fruits")
	if strings.Contains(planeText(p), "Apple") {
		t.Fatal("collapsed tree showed a child")
	}
	if !strings.Contains(planeText(p), "▶") {
		t.Fatalf("disclosure\n%s", planeText(p))
	}
	tr.Offer(keyCode(daifuku.KeyRight))
	if !roots[0].Expanded() {
		t.Fatal("right should expand")
	}
	tr.Draw()
	flushContains(t, scr, out, "Apple")
	tr.Offer(keyCode(daifuku.KeyDown))
	if tr.Focused().Text != "Apple" {
		t.Fatalf("down %s", tr.Focused().Text)
	}
	tr.Offer(keyCode(daifuku.KeyLeft))
	if tr.Focused().Text != "Fruits" {
		t.Fatalf("left %s", tr.Focused().Text)
	}
	tr.Offer(keyCode(daifuku.KeyLeft))
	if roots[0].Expanded() {
		t.Fatal("left on an open branch should collapse it")
	}
	roots[0].Expand()
	if !tr.Offer(keyRune('/', 0)) || !tr.Searching() {
		t.Fatal("slash")
	}
	tr.Offer(keyRune('a', 0))
	tr.Offer(keyRune('p', 0))
	tr.Offer(keyCode(daifuku.KeyEnter))
	if tr.Searching() || tr.Query() != "ap" {
		t.Fatalf("query %q searching %v", tr.Query(), tr.Searching())
	}
	tr.Draw()
	text := planeText(p)
	if !strings.Contains(text, "Apple") || !strings.Contains(text, "Apricot") || strings.Contains(text, "Banana") {
		t.Fatalf("filter\n%s", text)
	}
	if !strings.Contains(text, "/ap") {
		t.Fatalf("prompt\n%s", text)
	}
	first := tr.Focused().Text
	tr.Offer(keyRune('n', 0))
	if tr.Focused().Text == first || tr.Focused().Text == "Fruits" {
		t.Fatalf("next match %s", tr.Focused().Text)
	}
	tr.Offer(keyCode(daifuku.KeyEscape))
	if tr.Query() != "" {
		t.Fatal("escape should clear the query")
	}
	tr.Draw()
	flushContains(t, scr, out, "Banana")
}

func TestTreeMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 8, true)
	roots := sampleTree()
	tr, err := NewTree(p, TreeOptions{Roots: roots})
	if err != nil {
		t.Fatal(err)
	}
	tr.Draw()
	// Indent 0, disclosure at column 0.
	if !tr.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if !roots[0].Expanded() || tr.Focused().Text != "Fruits" {
		t.Fatal("disclosure click")
	}
	tr.Draw()
	if !tr.Offer(mouseAt(4, 1, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("child click")
	}
	if tr.Focused().Text != "Apple" {
		t.Fatalf("child %s", tr.Focused().Text)
	}
	if !tr.Offer(mouseAt(4, 1, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	if tr.Focused().Text != "Apricot" {
		t.Fatalf("wheel %s", tr.Focused().Text)
	}
}

func TestTreeIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 8, false)
	roots := sampleTree()
	tr, err := NewTree(p, TreeOptions{Roots: roots})
	if err != nil {
		t.Fatal(err)
	}
	tr.Draw()
	if tr.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	if roots[0].Expanded() {
		t.Fatal("click expanded a node")
	}
}

func TestTreeEmpty(t *testing.T) {
	_, p, _ := openWidgets(t, 10, 4, false)
	if _, err := NewTree(p, TreeOptions{}); err != ErrEmpty {
		t.Fatal("empty")
	}
	if _, err := NewTree(nil, TreeOptions{Roots: sampleTree()}); err != ErrNilPlane {
		t.Fatal("nil")
	}
}
