package main

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/IMetZach/daifuku"
)

func TestFadesExampleDrawAndResize(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	scr, err := daifuku.Open(
		daifuku.WithInput(pr),
		daifuku.WithOutput(&bytes.Buffer{}),
		daifuku.WithSize(24, 8),
		daifuku.WithoutTTY(),
		daifuku.WithTick(20*time.Millisecond),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()
	app := newFade(scr)
	defer app.plane.Close()
	if err := app.draw(); err != nil {
		t.Fatal(err)
	}
	app.handle(daifuku.TickEvent{Time: time.Now()})
	app.handle(daifuku.ResizeEvent{Width: 16, Height: 6})
	if err := app.draw(); err != nil {
		t.Fatal(err)
	}
	c, ok := app.plane.Cell(1, 1)
	if !ok || c.Text != "f" {
		t.Fatalf("glyph %+v ok %v", c, ok)
	}
}
