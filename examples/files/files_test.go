package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

func TestFileBrowserExampleDraws(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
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
		daifuku.WithSize(40, 12),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
		daifuku.WithMouse(daifuku.MouseButtons),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()
	plane := scr.NewPlane(0, 0, 40, 12)
	browser, err := widgets.NewFileBrowser(plane, widgets.FileBrowserOptions{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	browser.Draw()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		t.Fatal("flush wrote nothing")
	}
}
