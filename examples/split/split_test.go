package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestSplitLayout(t *testing.T) {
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
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()
	left := scr.NewPlane(0, 0, 1, 1)
	right := scr.NewPlane(0, 0, 1, 1)
	if err := layout(scr, left, right); err != nil {
		t.Fatal(err)
	}
	lw, lh := left.Size()
	rw, rh := right.Size()
	rx, ry := right.Origin()
	if lw != 40 || rw != 40 || lh != 24 || rh != 24 || rx != 40 || ry != 0 {
		t.Fatalf("left %dx%d right %dx%d at %d,%d", lw, lh, rw, rh, rx, ry)
	}
	scr.Close()
	// A second Open is the resize stand-in: layout follows the screen size.
	scr, err = daifuku.Open(
		daifuku.WithInput(pr),
		daifuku.WithOutput(&bytes.Buffer{}),
		daifuku.WithSize(21, 5),
		daifuku.WithoutTTY(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()
	left = scr.NewPlane(0, 0, 1, 1)
	right = scr.NewPlane(0, 0, 1, 1)
	if err := layout(scr, left, right); err != nil {
		t.Fatal(err)
	}
	lw, _ = left.Size()
	rw, _ = right.Size()
	rx, _ = right.Origin()
	if lw+rw != 21 || rx != lw {
		t.Fatalf("reflow left %d right %d origin %d", lw, rw, rx)
	}
}
