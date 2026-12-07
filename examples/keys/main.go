// Command keys prints each key as it arrives. It is the smallest event loop.
//
//	go run ./examples/keys
//
// Quit with q, Q, or Ctrl-C. Mouse tracking stays off.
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
	defer scr.Close()

	var last string
	draw := func() error {
		w, h := scr.Size()
		scr.Clear()
		scr.SetString(0, 0, "keys", daifuku.Style{}.WithAttr(daifuku.Bold))
		if h > 2 {
			scr.SetString(0, 2, last, daifuku.Style{}.WithFG(daifuku.Indexed(daifuku.Yellow)))
		}
		if h > 3 {
			scr.SetString(0, h-1, "q quits", daifuku.Style{}.WithAttr(daifuku.Dim))
		}
		_ = w
		return scr.Flush()
	}
	if err := draw(); err != nil {
		return
	}
	for ev := range scr.Events() {
		switch ev := ev.(type) {
		case daifuku.SignalEvent:
			return
		case daifuku.ResizeEvent:
			if err := draw(); err != nil {
				return
			}
		case daifuku.KeyEvent:
			if quit(ev.Key) {
				return
			}
			last = ev.Key.String()
			if err := draw(); err != nil {
				return
			}
		}
	}
}

func quit(k daifuku.Key) bool {
	if k.Code == daifuku.KeyRune && k.Mod == 0 && (k.Rune == 'q' || k.Rune == 'Q') {
		return true
	}
	return k.IsCtrl('c')
}
