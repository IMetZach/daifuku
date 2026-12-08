package widgets

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IMetZach/daifuku"
)

func waitText(t *testing.T, text func() string, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(text(), want) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q, have %q", want, text())
}

func TestFDPlaneScrollAndBuffer(t *testing.T) {
	scr, p, out := openWidgets(t, 20, 3, true)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	fp, err := NewFDPlane(p, r, FDOptions{MaxLines: 4})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fp.Close() })
	if _, err := w.Write([]byte("L0\nL1\nL2\nL3\nL4\n")); err != nil {
		t.Fatal(err)
	}
	waitText(t, fp.Text, "L4")
	lines := fp.Lines()
	if len(lines) != 4 || lines[0] != "L1" || lines[3] != "L4" {
		t.Fatalf("scrollback %v", lines)
	}
	fp.Draw()
	flushContains(t, scr, out, "L4")
	if !strings.Contains(planeRow(p, 2), "L4") {
		t.Fatalf("tail\n%s", planeText(p))
	}
	if !fp.Offer(keyCode(daifuku.KeyHome)) || fp.Follow() {
		t.Fatal("home should stop following")
	}
	fp.Draw()
	if !strings.Contains(planeRow(p, 0), "L1") {
		t.Fatalf("home view\n%s", planeText(p))
	}
	if !fp.Offer(keyCode(daifuku.KeyEnd)) || !fp.Follow() {
		t.Fatal("end")
	}
	fp.Draw()
	if !strings.Contains(planeRow(p, 2), "L4") {
		t.Fatalf("end view\n%s", planeText(p))
	}
	if !fp.Offer(mouseAt(1, 1, daifuku.ButtonWheelUp, daifuku.MouseWheel)) {
		t.Fatal("wheel")
	}
	if fp.Follow() {
		t.Fatal("wheel should release the tail")
	}
	fp.Draw()
	if strings.Contains(planeRow(p, 2), "L4") && strings.Contains(planeRow(p, 0), "L2") {
		// one notch up from L2 L3 L4 is L1 L2 L3
	}
	if !strings.Contains(planeRow(p, 0), "L1") {
		t.Fatalf("wheel view\n%s", planeText(p))
	}
	if _, err := w.Write([]byte("partial")); err != nil {
		t.Fatal(err)
	}
	waitPartial(t, fp)
	fp.SetFollow(true)
	fp.Draw()
	if !strings.Contains(planeText(p), "partial") {
		t.Fatalf("partial\n%s", planeText(p))
	}
	w.Close()
	if err := fp.Close(); err != nil {
		t.Fatal(err)
	}
	if err := fp.Close(); err != nil {
		t.Fatal("second close")
	}
}

func waitPartial(t *testing.T, fp *FDPlane) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		fp.mu.Lock()
		got := fp.buf.String()
		fp.mu.Unlock()
		if strings.Contains(got, "partial") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("partial line did not arrive")
}

func TestFDPlaneIgnoresMouseWhenDisabled(t *testing.T) {
	_, p, _ := openWidgets(t, 20, 3, false)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	fp, err := NewFDPlane(p, r, FDOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fp.Close() })
	if _, err := w.Write([]byte("one\ntwo\nthree\nfour\n")); err != nil {
		t.Fatal(err)
	}
	waitText(t, fp.Text, "four")
	fp.Draw()
	before := planeText(p)
	if fp.Offer(mouseAt(1, 1, daifuku.ButtonWheelUp, daifuku.MouseWheel)) {
		t.Fatal("mouse handled while tracking is off")
	}
	fp.Draw()
	if planeText(p) != before {
		t.Fatal("view changed")
	}
}

func TestFDPlaneNil(t *testing.T) {
	_, p, _ := openWidgets(t, 8, 2, false)
	if _, err := NewFDPlane(nil, os.Stdout, FDOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
	if _, err := NewFDPlane(p, nil, FDOptions{}); err != ErrNilFile {
		t.Fatal(err)
	}
	if _, err := NewSubprocess(nil, "true", nil, SubprocessOptions{}); err != ErrNilPlane {
		t.Fatal(err)
	}
	if _, err := NewSubprocess(p, "", nil, SubprocessOptions{}); err != ErrEmpty {
		t.Fatal(err)
	}
}

func TestSubprocessOutput(t *testing.T) {
	if os.Getenv("DAIFUKU_WIDGET_HELPER") == "1" {
		fmt.Fprintln(os.Stdout, "child-ok")
		os.Exit(0)
	}
	_, p, _ := openWidgets(t, 20, 4, false)
	sub, err := NewSubprocess(p, os.Args[0], []string{"-test.run=^TestSubprocessOutput$"}, SubprocessOptions{
		Env: append(os.Environ(), "DAIFUKU_WIDGET_HELPER=1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sub.Close() })
	waitText(t, sub.Text, "child-ok")
	sub.Draw()
	if !strings.Contains(planeText(p), "child-ok") {
		t.Fatalf("plane\n%s", planeText(p))
	}
	if err := sub.Close(); err != nil {
		t.Fatal(err)
	}
}
