//go:build windows

package term

import (
	"bytes"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestConsoleRawRoundTrip(t *testing.T) {
	in, err := windows.GetStdHandle(windows.STD_INPUT_HANDLE)
	if err != nil || !IsTerminal(int(in)) {
		r, _, e := procAllocConsole.Call()
		if r == 0 {
			t.Fatalf("stdin is not a console (%v) and AllocConsole failed: %v", err, e)
		}
		t.Cleanup(func() { procFreeConsole.Call() })
		in, err = windows.GetStdHandle(windows.STD_INPUT_HANDLE)
		if err != nil {
			t.Fatal(err)
		}
	}
	st, err := MakeRaw(int(in))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Restore()

	if st.vtInput && !modeHas(st.in, windows.ENABLE_VIRTUAL_TERMINAL_INPUT) {
		t.Fatal("VT input bit missing")
	}
	if !st.vtInput && !modeHas(st.in, windows.ENABLE_WINDOW_INPUT) {
		t.Fatal("record mode missing")
	}
	if st.hasOut && !modeHas(st.out, windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) {
		t.Fatal("VT output bit missing")
	}
	if st.hasOut && getConsoleOutputCP() != cpUTF8 {
		t.Fatalf("output code page %d", getConsoleOutputCP())
	}
	// Line input, echo, and processed input stay off.
	var mode uint32
	if err := windows.GetConsoleMode(st.in, &mode); err != nil {
		t.Fatal(err)
	}
	if mode&(windows.ENABLE_LINE_INPUT|windows.ENABLE_ECHO_INPUT|windows.ENABLE_PROCESSED_INPUT) != 0 {
		t.Fatalf("raw input mode %#x", mode)
	}
	w, h, err := GetSize(int(in))
	if err != nil || w < 1 || h < 1 {
		t.Fatalf("size %dx%d %v", w, h, err)
	}

	rec := inputRecord{EventType: keyEvent}
	rec.Info[0] = 1
	rec.Info[4] = 1
	rec.Info[6] = 'A'
	rec.Info[10] = 'a'
	var wrote uint32
	r, _, e := procWriteConsoleInputW.Call(
		uintptr(st.in),
		uintptr(unsafe.Pointer(&rec)),
		1,
		uintptr(unsafe.Pointer(&wrote)),
	)
	if r == 0 {
		t.Fatalf("WriteConsoleInput: %v", e)
	}
	buf := make([]byte, 64)
	n, err := PollRead(int(in), buf, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf[:n], []byte("a")) {
		t.Fatalf("read %q", buf[:n])
	}

	orig := st.inMode
	if err := st.Restore(); err != nil {
		t.Fatal(err)
	}
	if err := windows.GetConsoleMode(st.in, &mode); err != nil {
		t.Fatal(err)
	}
	if mode != orig {
		t.Fatalf("mode %#x want %#x", mode, orig)
	}
}
