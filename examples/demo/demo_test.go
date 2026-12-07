package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func openDemo(t *testing.T, w, h int) *daifuku.Screen {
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

func TestDemoDrawsEveryPage(t *testing.T) {
	sizes := [][2]int{{1, 1}, {12, 6}, {40, 14}, {80, 24}}
	for _, sz := range sizes {
		scr := openDemo(t, sz[0], sz[1])
		app := newApp(scr)
		for page := 0; page < 4; page++ {
			app.page = page
			if err := app.draw(); err != nil {
				t.Fatalf("%dx%d page %d: %v", sz[0], sz[1], page, err)
			}
		}
		app.page = 1
		app.sel = 0
		if err := app.draw(); err != nil {
			t.Fatal(err)
		}
		before, _ := app.cards[0].p.Origin()
		if _, err := app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRight}}); err != nil {
			t.Fatal(err)
		}
		after, _ := app.cards[0].p.Origin()
		if sz[0] >= 40 && after != before+1 {
			t.Fatalf("%dx%d card origin %d -> %d", sz[0], sz[1], before, after)
		}
	}
}

func TestDemoQuitAndPaint(t *testing.T) {
	scr := openDemo(t, 80, 24)
	app := newApp(scr)
	quit, err := app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: 'q'}})
	if err != nil || !quit {
		t.Fatalf("quit %v %v", quit, err)
	}
	app = newApp(scr)
	app.page = 2
	if err := app.draw(); err != nil {
		t.Fatal(err)
	}
	ox, oy := app.canvas.Origin()
	if _, err := app.handle(daifuku.MouseEvent{
		X: ox + 1, Y: oy + 1,
		Button: daifuku.ButtonLeft,
		Action: daifuku.MousePress,
	}); err != nil {
		t.Fatal(err)
	}
	if !scr.Info().MouseEnabled {
		t.Fatal("demo should enable mouse")
	}
	if !strings.Contains(app.log[len(app.log)-1], "mouse") {
		t.Fatalf("log %v", app.log)
	}
}
