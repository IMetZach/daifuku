// Command files is a directory picker built on the FileBrowser widget.
//
//	go run ./examples/files
//	go run ./examples/files /tmp
//
// Arrows, j, and k move. Right opens a directory. Left or Backspace opens
// the parent. Enter confirms a file. Slash filters by name. Period toggles
// hidden files. Escape cancels. q also quits. Mouse tracking is on.
package main

import (
	"fmt"
	"os"

	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

func main() {
	root := ""
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	scr, err := daifuku.Open(daifuku.WithMouse(daifuku.MouseButtons))
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	w, h := scr.Size()
	plane := scr.NewPlane(0, 0, w, h)
	browser, err := widgets.NewFileBrowser(plane, widgets.FileBrowserOptions{
		Root: root,
		Mode: widgets.FileSelectFiles,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer browser.Close()

	draw := func() error {
		nw, nh := scr.Size()
		plane.Resize(nw, nh)
		browser.Draw()
		return scr.Flush()
	}
	if err := draw(); err != nil {
		return
	}
	for ev := range scr.Events() {
		switch e := ev.(type) {
		case daifuku.SignalEvent:
			return
		case daifuku.ResizeEvent:
			if err := draw(); err != nil {
				return
			}
			continue
		case daifuku.KeyEvent:
			if e.Key.Rune == 'q' && !browser.Filtering() {
				return
			}
		}
		browser.Offer(ev)
		if path, confirmed, done := browser.Result(); done {
			scr.Close()
			if confirmed {
				fmt.Println(path)
			}
			return
		}
		if err := draw(); err != nil {
			return
		}
	}
}
