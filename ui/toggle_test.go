package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestToggleNil(t *testing.T) {
	if _, err := NewToggle(nil, ToggleOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestToggleKeys(t *testing.T) {
	_, p, _ := openUI(t, 16, 1, false)
	tog, err := NewToggle(p, ToggleOptions{Label: "Notify"})
	if err != nil {
		t.Fatal(err)
	}
	tog.SetFocused(true)
	tog.Draw()
	if !strings.Contains(planeRow(p, 0), "[ ] Notify") {
		t.Fatalf("off %q", planeRow(p, 0))
	}
	tog.Offer(keyRune(' '))
	if !tog.Checked() || tog.Value() != "true" {
		t.Fatal("space")
	}
	tog.Draw()
	if !strings.Contains(planeRow(p, 0), "[x] Notify") {
		t.Fatalf("on %q", planeRow(p, 0))
	}
	tog.Offer(keyCode(daifuku.KeyEnter))
	if tog.Checked() {
		t.Fatal("enter")
	}
	tog.SetChecked(true)
	if !tog.Checked() {
		t.Fatal("set")
	}
	tog.Reset()
	if tog.Checked() {
		t.Fatal("reset")
	}
}

func TestToggleMouse(t *testing.T) {
	_, p, _ := openUI(t, 16, 1, false)
	tog, err := NewToggle(p, ToggleOptions{Label: "On"})
	if err != nil {
		t.Fatal(err)
	}
	tog.Draw()
	if tog.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse without tracking")
	}

	_, p, _ = openUI(t, 16, 1, true)
	tog, err = NewToggle(p, ToggleOptions{Label: "On"})
	if err != nil {
		t.Fatal(err)
	}
	tog.Draw()
	if !tog.Offer(mouseAt(0, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	if !tog.Checked() {
		t.Fatal("click toggle")
	}
}
