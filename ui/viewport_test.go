package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestViewportNil(t *testing.T) {
	if _, err := NewViewport(nil, ViewportOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestViewportScrollKeys(t *testing.T) {
	_, p, _ := openUI(t, 12, 3, false)
	v, err := NewViewport(p, ViewportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for i := 0; i < 10; i++ {
		lines = append(lines, fmt.Sprintf("line-%d", i))
	}
	v.SetLines(lines)
	v.Draw()
	if !strings.Contains(planeText(p), "line-0") || strings.Contains(planeText(p), "line-5") {
		t.Fatalf("top\n%s", planeText(p))
	}
	v.Offer(keyRune('j'))
	v.Draw()
	if !strings.Contains(planeText(p), "line-1") {
		t.Fatalf("j\n%s", planeText(p))
	}
	v.Offer(keyCode(daifuku.KeyDown))
	v.Offer(keyRune('k'))
	_, y := v.Offset()
	if y != 1 {
		t.Fatalf("k offset %d", y)
	}
	v.Offer(keyCode(daifuku.KeyPgDown))
	_, y = v.Offset()
	if y != 4 {
		t.Fatalf("pgdn %d", y)
	}
	v.Offer(keyCode(daifuku.KeyEnd))
	v.Draw()
	if !strings.Contains(planeText(p), "line-9") {
		t.Fatalf("end\n%s", planeText(p))
	}
	v.Offer(keyRune('g'))
	_, y = v.Offset()
	if y != 0 {
		t.Fatalf("g %d", y)
	}
	v.Offer(keyRune('G'))
	v.Draw()
	if !strings.Contains(planeText(p), "line-9") {
		t.Fatalf("G\n%s", planeText(p))
	}
	v.Offer(keyCode(daifuku.KeyHome))
	v.Offer(keyCode(daifuku.KeyPgUp))
	_, y = v.Offset()
	if y != 0 {
		t.Fatalf("home %d", y)
	}
}

func TestViewportHorizontalWhenUnwrapped(t *testing.T) {
	_, p, _ := openUI(t, 6, 2, false)
	v, err := NewViewport(p, ViewportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	v.SetLines([]string{"abcdefghij"})
	v.Draw()
	if strings.Contains(planeRow(p, 0), "g") {
		t.Fatalf("clipped %q", planeRow(p, 0))
	}
	v.Offer(keyRune('l'))
	v.Offer(keyCode(daifuku.KeyRight))
	v.Draw()
	x, _ := v.Offset()
	if x != 2 {
		t.Fatalf("pan %d", x)
	}
	v.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRight, Mod: daifuku.ModShift}})
	x, _ = v.Offset()
	if x != 3 {
		t.Fatalf("shift-right %d", x)
	}
	v.Offer(keyRune('h'))
	v.Offer(keyCode(daifuku.KeyLeft))
	x, _ = v.Offset()
	if x != 1 {
		t.Fatalf("left %d", x)
	}

	_, p, _ = openUI(t, 6, 2, false)
	v, err = NewViewport(p, ViewportOptions{Wrap: true})
	if err != nil {
		t.Fatal(err)
	}
	v.SetLines([]string{"abcdefghij"})
	v.Draw()
	if v.Offer(keyCode(daifuku.KeyRight)) {
		t.Fatal("wrapped right")
	}
	if !strings.Contains(planeText(p), "abcdef") || !strings.Contains(planeText(p), "ghij") {
		t.Fatalf("wrap\n%s", planeText(p))
	}
}

func TestViewportStyledSpans(t *testing.T) {
	_, p, _ := openUI(t, 10, 2, false)
	v, err := NewViewport(p, ViewportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bold := daifuku.Style{}.WithAttr(daifuku.Bold)
	rev := daifuku.Style{}.WithAttr(daifuku.Reverse)
	v.SetSpans([][]Span{{
		{Text: "ab", Style: bold},
		{Text: "cd", Style: rev},
	}})
	v.Draw()
	c0, _ := p.Cell(0, 0)
	c2, _ := p.Cell(2, 0)
	if c0.Style.Attr&daifuku.Bold == 0 {
		t.Fatal("bold span")
	}
	if c2.Style.Attr&daifuku.Reverse == 0 {
		t.Fatal("reverse span")
	}
	if !strings.HasPrefix(planeRow(p, 0), "abcd") {
		t.Fatalf("text %q", planeRow(p, 0))
	}
}

func TestViewportWriteFollowAndMaxLines(t *testing.T) {
	_, p, _ := openUI(t, 10, 3, false)
	v, err := NewViewport(p, ViewportOptions{Follow: true, MaxLines: 5})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		if _, err := fmt.Fprintf(v, "n%d\n", i); err != nil {
			t.Fatal(err)
		}
	}
	if v.LineCount() != 5 {
		t.Fatalf("max lines %d", v.LineCount())
	}
	v.Draw()
	text := planeText(p)
	if !strings.Contains(text, "n7") || strings.Contains(text, "n2") {
		t.Fatalf("follow\n%s", text)
	}
	v.Offer(keyRune('g'))
	if v.Follow() {
		t.Fatal("scroll should release follow")
	}
	v.Append("tail")
	v.AppendLine("!")
	if v.LineCount() != 5 {
		t.Fatalf("append max %d", v.LineCount())
	}
	v.Clear()
	if v.LineCount() != 0 {
		t.Fatal("clear")
	}
}

func TestViewportScrollbars(t *testing.T) {
	_, p, _ := openUI(t, 8, 4, false)
	v, err := NewViewport(p, ViewportOptions{Scrollbars: true})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for i := 0; i < 12; i++ {
		lines = append(lines, fmt.Sprintf("r%d-xxxxxx", i))
	}
	v.SetLines(lines)
	v.Draw()
	if cellRune(p, 7, 0) != '█' && cellRune(p, 7, 0) != '│' {
		t.Fatalf("vbar %q\n%s", planeRow(p, 0), planeText(p))
	}
	found := false
	for y := 0; y < 4; y++ {
		r := cellRune(p, 7, y)
		if r == '█' || r == '│' {
			found = true
		}
	}
	if !found {
		t.Fatalf("no vertical scrollbar\n%s", planeText(p))
	}
	bottom := planeRow(p, 3)
	if !strings.ContainsRune(bottom, '─') && !strings.ContainsRune(bottom, '█') {
		t.Fatalf("no horizontal scrollbar %q", bottom)
	}
}

func TestViewportMouseOptIn(t *testing.T) {
	_, p, _ := openUI(t, 10, 3, false)
	v, err := NewViewport(p, ViewportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	v.SetLines([]string{"a", "b", "c", "d", "e"})
	v.Draw()
	if v.Offer(mouseAt(0, 0, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("mouse without tracking")
	}

	_, p, _ = openUI(t, 10, 3, true)
	v, err = NewViewport(p, ViewportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	v.SetLines([]string{"a", "b", "c", "d", "e"})
	v.Draw()
	if !v.Offer(mouseAt(1, 1, daifuku.ButtonWheelDown, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	_, y := v.Offset()
	if y != 1 {
		t.Fatalf("wheel offset %d", y)
	}
}

func TestViewportResizeNoGhosting(t *testing.T) {
	scr, p, _ := openUI(t, 12, 4, false)
	v, err := NewViewport(p, ViewportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	v.SetLines([]string{"aaaaaaaaaaaa", "bbbbbbbbbbbb", "cccccccccccc", "dddddddddddd", "eeeeeeeeeeee"})
	v.Offer(keyCode(daifuku.KeyEnd))
	v.Draw()
	p.Resize(6, 2)
	v.Resize()
	v.Draw()
	text := planeText(p)
	if strings.Contains(text, "aaaa") {
		t.Fatalf("ghost\n%s", text)
	}
	_, y := v.Offset()
	if y < 0 {
		t.Fatalf("offset %d", y)
	}
	w, h := p.Size()
	if w != 6 || h != 2 {
		t.Fatalf("size %dx%d", w, h)
	}
	probe := scr.NewPlane(0, 0, 1, 1)
	if probe.Z() > 3 {
		t.Fatalf("viewport leaked planes z=%d", probe.Z())
	}
	probe.Close()
}

func TestViewportZeroStyleFallback(t *testing.T) {
	_, p, _ := openUI(t, 6, 2, false)
	v, err := NewViewport(p, ViewportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	v.SetLines([]string{"hi"})
	v.Draw()
	c, ok := p.Cell(0, 0)
	if !ok || c.Style != (daifuku.Style{}) {
		t.Fatalf("zero style %+v", c.Style)
	}
}
