//go:build windows

package term

import (
	"bytes"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TestConsoleRawRoundTrip drives a real console. GitHub Actions redirects
// stdin, and AllocConsole then fails with access denied because the process
// already has a console. CONIN$ and CONOUT$ are that console. The test fails
// if none of those handles can be opened; it does not skip.
func TestConsoleRawRoundTrip(t *testing.T) {
	in, out, cleanup := acquireConsole(t)
	t.Cleanup(cleanup)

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
	var inMode uint32
	if err := windows.GetConsoleMode(st.in, &inMode); err != nil {
		t.Fatal(err)
	}
	if inMode&(windows.ENABLE_LINE_INPUT|windows.ENABLE_ECHO_INPUT|windows.ENABLE_PROCESSED_INPUT) != 0 {
		t.Fatalf("raw input mode %#x", inMode)
	}

	// MakeRaw enables VT on the process stdout handle. When that handle is
	// a pipe, apply the same call to the console screen buffer directly.
	if st.hasOut {
		if !modeHas(st.out, windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) {
			t.Fatal("VT output bit missing")
		}
		if getConsoleOutputCP() != cpUTF8 {
			t.Fatalf("output code page %d", getConsoleOutputCP())
		}
	} else {
		var saved uint32
		if err := windows.GetConsoleMode(out, &saved); err != nil {
			t.Fatal(err)
		}
		if err := enableOutputVT(out, saved); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = windows.SetConsoleMode(out, saved) })
		if !modeHas(out, windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) {
			t.Fatal("CONOUT$ VT bit missing")
		}
		prev := getConsoleOutputCP()
		if err := setConsoleOutputCP(cpUTF8); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = setConsoleOutputCP(prev) })
		if getConsoleOutputCP() != cpUTF8 {
			t.Fatalf("CONOUT$ code page %d", getConsoleOutputCP())
		}
	}

	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(out, &info); err != nil {
		t.Fatal(err)
	}
	w := int(info.Window.Right - info.Window.Left + 1)
	h := int(info.Window.Bottom - info.Window.Top + 1)
	if w < 1 || h < 1 {
		t.Fatalf("window %dx%d", w, h)
	}

	rec := inputRecord{EventType: keyEvent}
	rec.Info[0] = 1
	rec.Info[4] = 1
	rec.Info[6] = 'A'
	rec.Info[10] = 'a'
	var wrote uint32
	r, _, e := procWriteConsoleInputW.Call(
		uintptr(in),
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
	if err := windows.GetConsoleMode(in, &inMode); err != nil {
		t.Fatal(err)
	}
	if inMode != orig {
		t.Fatalf("mode %#x want %#x", inMode, orig)
	}
}

func acquireConsole(t *testing.T) (in, out windows.Handle, cleanup func()) {
	t.Helper()
	var notes []string
	if h, err := windows.GetStdHandle(windows.STD_INPUT_HANDLE); err == nil && IsTerminal(int(h)) {
		o, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
		if err != nil || !IsTerminal(int(o)) {
			o = mustDevice(t, `\\.\CONOUT$`)
		}
		return h, o, func() {}
	} else if err != nil {
		notes = append(notes, "stdin: "+err.Error())
	} else {
		notes = append(notes, "stdin is not a console")
	}
	if h, err := openDevice(`\\.\CONIN$`); err == nil && IsTerminal(int(h)) {
		return h, mustDevice(t, `\\.\CONOUT$`), func() {}
	} else if err != nil {
		notes = append(notes, "CONIN$: "+err.Error())
	}
	// AllocConsole fails with access denied when a console is already
	// attached. Detach first, then allocate a fresh one.
	procFreeConsole.Call()
	r, _, e := procAllocConsole.Call()
	if r == 0 {
		t.Fatalf("no console (%s); AllocConsole: %v", joinNotes(notes), e)
	}
	h, err := windows.GetStdHandle(windows.STD_INPUT_HANDLE)
	if err != nil || !IsTerminal(int(h)) {
		procFreeConsole.Call()
		t.Fatalf("AllocConsole input: %v", err)
	}
	o, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	if err != nil || !IsTerminal(int(o)) {
		procFreeConsole.Call()
		t.Fatalf("AllocConsole output: %v", err)
	}
	return h, o, func() { procFreeConsole.Call() }
}

func mustDevice(t *testing.T, name string) windows.Handle {
	t.Helper()
	h, err := openDevice(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return h
}

func openDevice(name string) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(
		p,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
}

func joinNotes(notes []string) string {
	if len(notes) == 0 {
		return "no detail"
	}
	out := notes[0]
	for _, n := range notes[1:] {
		out += "; " + n
	}
	return out
}
