package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/IMetZach/daifuku"
)

func openForm(t *testing.T, w, h int) *daifuku.Screen {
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

func TestFormExampleDrawAndResize(t *testing.T) {
	sizes := [][2]int{{1, 1}, {16, 8}, {40, 14}, {80, 24}}
	for _, sz := range sizes {
		scr := openForm(t, sz[0], sz[1])
		app, err := newApp(scr)
		if err != nil {
			t.Fatal(err)
		}
		app.draw()
		if err := scr.Flush(); err != nil {
			t.Fatal(err)
		}
		app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyTab}})
		app.handle(daifuku.ResizeEvent{Width: sz[0], Height: sz[1]})
		app.draw()
		if err := scr.Flush(); err != nil {
			t.Fatal(err)
		}
		planes := app.layout.Planes()
		field := app.form.Field(0).Plane()
		app.handle(daifuku.ResizeEvent{Width: sz[0] + 3, Height: sz[1] + 2})
		if app.layout.Planes()[0] != planes[0] {
			t.Fatal("resize replaced a layout plane")
		}
		if app.form.Field(0).Plane() != field {
			t.Fatal("resize replaced a field plane")
		}
		app.draw()
		app.close()
	}
}
