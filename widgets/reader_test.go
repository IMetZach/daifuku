package widgets

import (
	"testing"

	"github.com/IMetZach/daifuku"
)

func typeRunes(r *Reader, s string) {
	for _, ch := range s {
		r.Offer(keyRune(ch, 0))
	}
}

func TestReaderEditAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 20, 6, false)
	rd, err := NewReader(p, ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	typeRunes(rd, "hello")
	if rd.Text() != "hello" {
		t.Fatalf("text %q", rd.Text())
	}
	rd.Draw()
	flushContains(t, scr, out, "hello")
	rd.Offer(keyCode(daifuku.KeyBackspace))
	if rd.Text() != "hell" {
		t.Fatalf("backspace %q", rd.Text())
	}
	rd.Offer(keyCode(daifuku.KeyEnter))
	typeRunes(rd, "x")
	if rd.Text() != "hell\nx" {
		t.Fatalf("newline %q", rd.Text())
	}
	rd.Offer(keyCode(daifuku.KeyUp))
	rd.Offer(keyCode(daifuku.KeyEnd))
	typeRunes(rd, "o")
	if rd.Text() != "hello\nx" {
		t.Fatalf("up %q", rd.Text())
	}
	rd.Offer(keyRune('a', daifuku.ModCtrl))
	rd.Offer(keyRune('k', daifuku.ModCtrl))
	if rd.Text() != "\nx" {
		t.Fatalf("kill %q", rd.Text())
	}
	rd.Clear()
	typeRunes(rd, "hello world")
	rd.Offer(keyRune('w', daifuku.ModCtrl))
	if rd.Text() != "hello " {
		t.Fatalf("word %q", rd.Text())
	}
	rd.Offer(keyRune('u', daifuku.ModCtrl))
	if rd.Text() != "" {
		t.Fatalf("line kill %q", rd.Text())
	}
	rd.Offer(daifuku.PasteEvent{Text: "ab\tcd"})
	if rd.Text() != "ab    cd" {
		t.Fatalf("paste %q", rd.Text())
	}
	rd.Offer(keyCode(daifuku.KeyHome))
	rd.Offer(keyCode(daifuku.KeyDelete))
	if rd.Text() != "b    cd" {
		t.Fatalf("delete %q", rd.Text())
	}
	if rd.Offer(keyCode(daifuku.KeyF1)) {
		t.Fatal("function key consumed")
	}
}

func TestReaderPassKeysLeavesHostChords(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 4, false)
	rd, err := NewReader(p, ReaderOptions{
		PassKeys: []daifuku.Key{{Code: daifuku.KeyRune, Rune: 'k', Mod: daifuku.ModCtrl}},
	})
	if err != nil {
		t.Fatal(err)
	}
	typeRunes(rd, "hello")
	rd.Offer(keyRune('a', daifuku.ModCtrl))
	if rd.Offer(keyRune('k', daifuku.ModCtrl)) {
		t.Fatal("ctrl-k should be left for the host")
	}
	if rd.Text() != "hello" {
		t.Fatalf("passed ctrl-k edited %q", rd.Text())
	}
	rd.Offer(keyRune('e', daifuku.ModCtrl))
	if !rd.Offer(keyRune('u', daifuku.ModCtrl)) {
		t.Fatal("ctrl-u should still kill")
	}
	if rd.Text() != "" {
		t.Fatalf("ctrl-u %q", rd.Text())
	}

	def, err := NewReader(p, ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	typeRunes(def, "hello")
	def.Offer(keyRune('a', daifuku.ModCtrl))
	if !def.Offer(keyRune('k', daifuku.ModCtrl)) {
		t.Fatal("default ctrl-k")
	}
	if def.Text() != "" {
		t.Fatalf("default kill %q", def.Text())
	}
}

func TestReaderWrapAndWide(t *testing.T) {
	_, p, _ := openWidgets(t, 4, 4, false)
	rd, err := NewReader(p, ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	typeRunes(rd, "abcdefgh")
	rd.Draw()
	if planeRow(p, 0)[:4] != "abcd" || planeRow(p, 1)[:4] != "efgh" {
		t.Fatalf("wrap\n%q\n%q", planeRow(p, 0), planeRow(p, 1))
	}
	rd.Clear()
	typeRunes(rd, "あb")
	rd.Draw()
	cell, _ := p.Cell(0, 0)
	if cell.Text != "あ" || cell.Width != 2 {
		t.Fatalf("wide %+v", cell)
	}
	if rd.Text() != "あb" {
		t.Fatalf("wide text %q", rd.Text())
	}
}

func TestReaderNoWrapScroll(t *testing.T) {
	_, p, _ := openWidgets(t, 4, 2, false)
	rd, err := NewReader(p, ReaderOptions{NoWrap: true})
	if err != nil {
		t.Fatal(err)
	}
	typeRunes(rd, "abcdef")
	rd.Draw()
	row := planeRow(p, 0)
	if len(row) < 3 || row[0] == 'a' || row[:3] != "def" {
		t.Fatalf("scrolled %q", row)
	}
}

func TestReaderMouse(t *testing.T) {
	_, p, _ := openWidgets(t, 12, 3, true)
	rd, err := NewReader(p, ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	typeRunes(rd, "abcdef")
	rd.Draw()
	if !rd.Offer(mouseAt(2, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("click")
	}
	typeRunes(rd, "Z")
	if rd.Text() != "abZcdef" {
		t.Fatalf("click insert %q", rd.Text())
	}
}

func TestReaderIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 12, 3, false)
	rd, err := NewReader(p, ReaderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	typeRunes(rd, "abcdef")
	rd.Draw()
	if rd.Offer(mouseAt(2, 0, daifuku.ButtonLeft, daifuku.MousePress)) {
		t.Fatal("mouse handled while tracking is off")
	}
	typeRunes(rd, "Z")
	if rd.Text() != "abcdefZ" {
		t.Fatalf("text %q", rd.Text())
	}
}

func TestReaderNil(t *testing.T) {
	if _, err := NewReader(nil, ReaderOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
}
