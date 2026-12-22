package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

func TestSubprocessExampleDraw(t *testing.T) {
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
		daifuku.WithSize(40, 8),
		daifuku.WithoutTTY(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer scr.Close()
	plane := scr.NewPlane(0, 2, 40, 6)
	name, args := demoCommand()
	sub, err := widgets.NewSubprocess(plane, name, args, widgets.SubprocessOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer sub.Close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		sub.Draw()
		if err := scr.Flush(); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(sub.Text(), "daifuku subprocess") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("missing output %q", sub.Text())
}
