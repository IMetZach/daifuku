package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/IMetZach/daifuku"
)

func openLayout(t *testing.T, w, h int) *daifuku.Screen {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pr.Close()
		pw.Close()
	})
	scr, err := daifuku.Open(
		daifuku.WithInput(pr),
		daifuku.WithOutput(&bytes.Buffer{}),
		daifuku.WithSize(w, h),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
		daifuku.WithMouse(daifuku.MouseButtons),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { scr.Close() })
	return scr
}

func TestLayoutExampleDrawAndResize(t *testing.T) {
	sizes := [][2]int{{1, 1}, {12, 6}, {40, 14}, {80, 24}}
	for _, sz := range sizes {
		scr := openLayout(t, sz[0], sz[1])
		app, err := newApp(scr)
		if err != nil {
			t.Fatal(err)
		}
		app.draw()
		if err := scr.Flush(); err != nil {
			t.Fatal(err)
		}
		app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: 'a'}})
		app.handle(daifuku.ResizeEvent{Width: sz[0], Height: sz[1]})
		app.draw()
		if err := scr.Flush(); err != nil {
			t.Fatal(err)
		}
		planes := app.layout.Planes()
		app.handle(daifuku.ResizeEvent{Width: sz[0] + 3, Height: sz[1] + 2})
		if app.layout.Planes()[0] != planes[0] {
			t.Fatal("resize replaced a plane")
		}
		app.draw()
		app.close()
	}
}
