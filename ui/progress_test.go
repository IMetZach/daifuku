package ui

import (
	"strings"
	"testing"
)

func TestProgressBarNil(t *testing.T) {
	if _, err := NewProgressBar(nil, ProgressBarOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestProgressBarDeterminate(t *testing.T) {
	_, p, _ := openUI(t, 10, 1, false)
	bar, err := NewProgressBar(p, ProgressBarOptions{ShowPercent: true, Status: "copy"})
	if err != nil {
		t.Fatal(err)
	}
	bar.Set(0.5)
	bar.Draw()
	if !strings.Contains(planeRow(p, 0), "50%") || !strings.Contains(planeRow(p, 0), "copy") {
		t.Fatalf("percent/status %q", planeRow(p, 0))
	}
	bar.SetStatus("")
	plain, err := NewProgressBar(p, ProgressBarOptions{})
	if err != nil {
		t.Fatal(err)
	}
	plain.Set(0.5)
	plain.Draw()
	filled := 0
	for x := 0; x < 10; x++ {
		if cellRune(p, x, 0) == '█' {
			filled++
		}
	}
	if filled != 5 {
		t.Fatalf("filled %d text %q", filled, planeRow(p, 0))
	}
	bar.SetCount(1, 4)
	if bar.Progress() != 0.25 {
		t.Fatalf("count %v", bar.Progress())
	}
	bar.SetCount(3, 0)
	if bar.Progress() != 0 {
		t.Fatal("zero total")
	}
}

func TestProgressBarIndeterminateAndResize(t *testing.T) {
	_, p, _ := openUI(t, 12, 1, false)
	bar, err := NewProgressBar(p, ProgressBarOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bar.SetIndeterminate(true)
	bar.SetTick(0)
	bar.Draw()
	first := planeRow(p, 0)
	bar.SetTick(3)
	bar.Draw()
	second := planeRow(p, 0)
	if first == second {
		t.Fatalf("tick did not move %q", first)
	}
	if !bar.Indeterminate() {
		t.Fatal("indeterminate flag")
	}
	p.Resize(20, 2)
	bar.SetTick(1)
	bar.Draw()
	w, h := p.Size()
	if w != 20 || h != 2 {
		t.Fatalf("size %dx%d", w, h)
	}
	if cellRune(p, 0, 1) != '░' && cellRune(p, 0, 1) != '█' {
		t.Fatalf("resized row %q", planeRow(p, 1))
	}
}
