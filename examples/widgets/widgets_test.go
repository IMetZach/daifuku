package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IMetZach/daifuku"
)

func TestWidgetsTour(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	var out bytes.Buffer
	scr, err := daifuku.Open(
		daifuku.WithInput(pr),
		daifuku.WithOutput(&out),
		daifuku.WithSize(80, 24),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
		daifuku.WithMouse(daifuku.MouseButtons),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()

	app := newApp(scr)
	defer app.close()
	if len(app.pages) != 11 {
		t.Fatalf("pages %d", len(app.pages))
	}
	app.draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "menu") {
		t.Fatal("header missing from the off-screen buffer")
	}
	app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyDown}})
	app.draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(app.pages); i++ {
		app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: ']'}})
		app.draw()
		if err := scr.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: '9'}})
	if app.pages[app.which].name != "read" {
		t.Fatalf("digit landed on %s", app.pages[app.which].name)
	}
	// ']' still changes pages while the reader is focused. '0' would be inserted.
	app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: ']'}})
	if app.pages[app.which].name != "fd" {
		t.Fatalf("page after reader is %s", app.pages[app.which].name)
	}
	deadline := time.Now().Add(2 * time.Second)
	plane := app.pages[app.which].plane
	found := false
	for time.Now().Before(deadline) {
		app.draw()
		if err := scr.Flush(); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(planeString(plane), "daifuku fd plane") &&
			strings.Contains(out.String(), "daifuku") {
			found = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !found {
		t.Fatalf("subprocess output missing\n%s", planeString(plane))
	}
	app.handle(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: ']'}})
	if app.pages[app.which].name != "file" {
		t.Fatalf("page after fd is %s", app.pages[app.which].name)
	}
	app.draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
}

func planeString(p *daifuku.Plane) string {
	w, h := p.Size()
	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; {
			c, ok := p.Cell(x, y)
			if !ok {
				break
			}
			if c.Drawn && c.Text != "" {
				b.WriteString(c.Text)
			} else {
				b.WriteByte(' ')
			}
			step := c.Width
			if step < 1 {
				step = 1
			}
			x += step
		}
		b.WriteByte('\n')
	}
	return b.String()
}
