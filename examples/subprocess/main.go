// Command subprocess runs a short child and shows its output, pid, and
// exit status on a plane.
//
// Run it in a real terminal:
//
//	go run ./examples/subprocess
//
// q quits. The child is not started through a shell.
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

func main() {
	scr, err := daifuku.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		os.Exit(1)
	}
	defer scr.Close()

	w, h := scr.Size()
	plane := scr.NewPlane(0, 2, w, h-2)
	name, args := demoCommand()
	sub, err := widgets.NewSubprocess(plane, name, args, widgets.SubprocessOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "daifuku: %v\n", err)
		return
	}
	defer sub.Close()

	draw := func() error {
		w, h := scr.Size()
		scr.Clear()
		scr.SetString(0, 0, "subprocess  q quits", daifuku.Style{}.WithAttr(daifuku.Bold))
		status := fmt.Sprintf("pid %d", sub.Pid())
		select {
		case <-sub.Done():
			status = fmt.Sprintf("pid %d  exit %d", sub.Pid(), sub.ExitCode())
		default:
		}
		if h > 1 {
			scr.SetString(0, 1, status, daifuku.Style{})
		}
		if plane != nil {
			plane.Resize(w, max(1, h-2))
		}
		sub.Draw()
		return scr.Flush()
	}
	if err := draw(); err != nil {
		return
	}
	for ev := range scr.Events() {
		switch ev := ev.(type) {
		case daifuku.ResizeEvent:
			if err := draw(); err != nil {
				return
			}
		case daifuku.SignalEvent:
			return
		case daifuku.KeyEvent:
			if ev.Key.Rune == 'q' || ev.Key.Rune == 'Q' {
				return
			}
			sub.Offer(ev)
			if err := draw(); err != nil {
				return
			}
		}
	}
}

func demoCommand() (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/c", "echo daifuku subprocess"}
	}
	return "/bin/sh", []string{"-c", "printf '%s\\n' 'daifuku subprocess'"}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
