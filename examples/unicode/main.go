// Command unicode prints grapheme samples and the column width this
// screen uses for them. Ambiguous East Asian width stays 1. When the
// profile clusters graphemes, a ZWJ sequence is one cell. Otherwise each
// code point is measured on its own.
//
//	go run ./examples/unicode
//
// q quits.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/IMetZach/daifuku"
)

func pad(scr *daifuku.Screen, s string, cols int) string {
	w := scr.StringWidth(s)
	if w >= cols {
		return s
	}
	return s + strings.Repeat(" ", cols-w)
}

func main() {
	scr, err := daifuku.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	samples := []string{
		"A",
		"あ",
		"日本語",
		"café",
		"e\u0301",
		"😀",
		"👨‍👩‍👧",
	}
	draw := func() error {
		scr.Clear()
		scr.SetString(0, 0, "unicode", daifuku.Style{}.WithAttr(daifuku.Bold))
		scr.SetString(10, 0, "cluster and columns", daifuku.Style{}.WithAttr(daifuku.Dim))
		for i, s := range samples {
			line := fmt.Sprintf("%s  %d", pad(scr, s, 8), scr.StringWidth(s))
			scr.SetString(0, 2+i, line, daifuku.Style{})
		}
		_, h := scr.Size()
		if h > 2+len(samples) {
			scr.SetString(0, h-1, "q quits", daifuku.Style{}.WithAttr(daifuku.Dim))
		}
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
			if ev.Key.Code == daifuku.KeyRune && (ev.Key.Rune == 'q' || ev.Key.Rune == 'Q') && ev.Key.Mod == 0 {
				return
			}
			if ev.Key.IsCtrl('c') {
				return
			}
		}
	}
}
