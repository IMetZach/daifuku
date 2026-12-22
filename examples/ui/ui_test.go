package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestUIExampleDrawAndResize(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	scr, err := daifuku.Open(
		daifuku.WithInput(pr),
		daifuku.WithOutput(&bytes.Buffer{}),
		daifuku.WithSize(80, 24),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
		daifuku.WithMouse(daifuku.MouseButtons),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()
	app, err := newApp(scr)
	if err != nil {
		t.Fatal(err)
	}
	defer app.close()
	app.draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: 'm'}})
	app.draw()
	if !app.modal.Visible() {
		t.Fatal("modal")
	}
	app.handle(daifuku.ResizeEvent{Width: 80, Height: 24})
	app.draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyEscape}})
	if app.modal.Visible() {
		t.Fatal("escape")
	}
}
