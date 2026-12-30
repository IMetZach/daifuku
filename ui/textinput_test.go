package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func typeInput(in *TextInput, s string) {
	for _, ch := range s {
		in.Offer(keyRune(ch))
	}
}

func TestTextInputNil(t *testing.T) {
	if _, err := NewTextInput(nil, TextInputOptions{}); err != ErrNilPlane {
		t.Fatalf("nil plane: %v", err)
	}
}

func TestTextInputEditPlaceholderMask(t *testing.T) {
	_, p, _ := openUI(t, 8, 1, false)
	in, err := NewTextInput(p, TextInputOptions{Placeholder: "name", FocusStyle: daifuku.Style{}.WithAttr(daifuku.Reverse)})
	if err != nil {
		t.Fatal(err)
	}
	in.SetFocused(true)
	in.Draw()
	if !strings.Contains(planeRow(p, 0), "name") {
		t.Fatalf("placeholder %q", planeRow(p, 0))
	}
	typeInput(in, "hello")
	if in.Value() != "hello" {
		t.Fatalf("value %q", in.Value())
	}
	in.Offer(keyCode(daifuku.KeyBackspace))
	if in.Value() != "hell" {
		t.Fatalf("backspace %q", in.Value())
	}
	in.Offer(keyCode(daifuku.KeyHome))
	in.Offer(keyCode(daifuku.KeyDelete))
	if in.Value() != "ell" {
		t.Fatalf("delete %q", in.Value())
	}
	in.Offer(keyCode(daifuku.KeyEnd))
	in.Offer(daifuku.PasteEvent{Text: "o\nworld"})
	if in.Value() != "elloworld" {
		t.Fatalf("paste %q", in.Value())
	}
	in.Offer(keyRuneCtrl('a'))
	in.Offer(keyRuneCtrl('k'))
	if in.Value() != "" {
		t.Fatalf("kill %q", in.Value())
	}
	in.SetValue("one two")
	in.Offer(keyRuneCtrl('w'))
	if in.Value() != "one " {
		t.Fatalf("word %q", in.Value())
	}
	in.Offer(keyRuneCtrl('u'))
	if in.Value() != "" {
		t.Fatalf("ukill %q", in.Value())
	}

	masked, err := NewTextInput(p, TextInputOptions{Mask: '*', MaxLen: 4, Value: "abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	if masked.Value() != "abcd" {
		t.Fatalf("maxlen %q", masked.Value())
	}
	masked.Draw()
	if strings.Contains(planeRow(p, 0), "a") || !strings.Contains(planeRow(p, 0), "*") {
		t.Fatalf("mask %q", planeRow(p, 0))
	}
	masked.Offer(keyRune('z'))
	if masked.Value() != "abcd" {
		t.Fatalf("maxlen insert %q", masked.Value())
	}
}

func TestTextInputScrollAndValidate(t *testing.T) {
	_, p, _ := openUI(t, 4, 1, false)
	in, err := NewTextInput(p, TextInputOptions{Validate: Required()})
	if err != nil {
		t.Fatal(err)
	}
	in.SetFocused(true)
	typeInput(in, "abcdef")
	in.Draw()
	row := planeRow(p, 0)
	if strings.HasPrefix(strings.TrimRight(row, " "), "abcd") {
		t.Fatalf("expected horizontal scroll %q", row)
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("validate %v", err)
	}
	in.SetValue("")
	if err := in.Validate(); err == nil {
		t.Fatal("expected required")
	}
	if in.Error() == "" {
		t.Fatal("error text")
	}
}

func TestTextInputMouse(t *testing.T) {
	_, p, _ := openUI(t, 12, 1, false)
	in, err := NewTextInput(p, TextInputOptions{Value: "abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	in.Draw()
	if in.Offer(mouseAt(2, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse without tracking")
	}

	_, p, _ = openUI(t, 12, 1, true)
	in, err = NewTextInput(p, TextInputOptions{Value: "abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	in.Draw()
	if !in.Offer(mouseAt(2, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	in.Offer(keyRune('Z'))
	if in.Value() != "abZcdef" {
		t.Fatalf("click insert %q", in.Value())
	}
}

func TestTextInputPassKeysLeavesHostChords(t *testing.T) {
	_, p, _ := openUI(t, 16, 1, false)
	in, err := NewTextInput(p, TextInputOptions{
		Value:    "hello world",
		PassKeys: []daifuku.Key{{Code: daifuku.KeyRune, Rune: 'k', Mod: daifuku.ModCtrl}},
	})
	if err != nil {
		t.Fatal(err)
	}
	in.Offer(keyRuneCtrl('a'))
	if in.Offer(keyRuneCtrl('k')) {
		t.Fatal("ctrl-k should be left for the host")
	}
	if in.Value() != "hello world" {
		t.Fatalf("passed ctrl-k edited %q", in.Value())
	}
	if in.Offer(keyRuneCtrl('K')) {
		t.Fatal("ctrl-K should match the listed chord")
	}
	in.Offer(keyRuneCtrl('e'))
	if !in.Offer(keyRuneCtrl('u')) {
		t.Fatal("ctrl-u should still kill")
	}
	if in.Value() != "" {
		t.Fatalf("ctrl-u %q", in.Value())
	}

	def, err := NewTextInput(p, TextInputOptions{Value: "hello world"})
	if err != nil {
		t.Fatal(err)
	}
	def.Offer(keyRuneCtrl('a'))
	if !def.Offer(keyRuneCtrl('k')) {
		t.Fatal("default ctrl-k")
	}
	if def.Value() != "" {
		t.Fatalf("default kill %q", def.Value())
	}
}

func keyRuneCtrl(r rune) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: r, Mod: daifuku.ModCtrl}}
}
