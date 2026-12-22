package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestPilesExampleDrawAndResize(t *testing.T) {
	sizes := [][2]int{{1, 1}, {20, 8}, {40, 12}}
	for _, sz := range sizes {
		pr, pw, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		scr, err := daifuku.Open(
			daifuku.WithInput(pr),
			daifuku.WithOutput(&bytes.Buffer{}),
			daifuku.WithSize(sz[0], sz[1]),
			daifuku.WithoutTTY(),
		)
		if err != nil {
			pr.Close()
			pw.Close()
			t.Fatal(err)
		}
		app := newPiles(scr)
		if err := app.draw(); err != nil {
			t.Fatal(err)
		}
		app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: 'r'}})
		app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRight}})
		app.handle(daifuku.ResizeEvent{Width: sz[0], Height: sz[1]})
		if err := app.draw(); err != nil {
			t.Fatal(err)
		}
		app.red.Resize(8, 3)
		if err := app.draw(); err != nil {
			t.Fatal(err)
		}
		app.close()
		scr.Close()
		pw.Close()
		pr.Close()
	}
}
