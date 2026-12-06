// Command hello is the phase-1 demo: it draws a line of text, shows the
// terminal size, updates that size on resize, echoes keypresses, and quits
// on q, Q, or Ctrl-C.
//
// Run it in a real terminal:
//
//	go run ./examples/hello
package main

import (
	"fmt"
	"os"

	"github.com/IMetZach/daifuku"
)

func main() {
	scr, err := daifuku.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	// Close restores the terminal on return and if this goroutine panics.
	defer scr.Close()

	var last string
	draw := func() error {
		w, h := scr.Size()
		scr.Clear()
		title := daifuku.Style{}.WithAttr(daifuku.Bold).WithFG(daifuku.Indexed(daifuku.Cyan))
		scr.SetString(0, 0, "daifuku", title)
		if h > 1 {
			scr.SetString(0, 1, fmt.Sprintf("size %dx%d", w, h), daifuku.Style{})
		}
		if h > 2 {
			scr.SetString(0, 2, "q or ctrl-c quits", daifuku.Style{}.WithAttr(daifuku.Dim))
		}
		if h > 4 && last != "" {
			scr.SetString(0, 4, "key: "+last, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Yellow)))
		}
		return scr.Flush()
	}

	if err := draw(); err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		return
	}

	for {
		ev, ok := <-scr.Events()
		if !ok {
			return
		}
		switch ev := ev.(type) {
		case daifuku.ResizeEvent:
			if err := draw(); err != nil {
				fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
				return
			}
		case daifuku.SignalEvent:
			return
		case daifuku.KeyEvent:
			if quitKey(ev.Key) {
				return
			}
			last = ev.Key.String()
			if err := draw(); err != nil {
				fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
				return
			}
		}
	}
}

func quitKey(k daifuku.Key) bool {
	if k.Code == daifuku.KeyRune && k.Mod == 0 && (k.Rune == 'q' || k.Rune == 'Q') {
		return true
	}
	return k.Code == daifuku.KeyRune && k.Mod == daifuku.ModCtrl && (k.Rune == 'c' || k.Rune == 'C')
}
