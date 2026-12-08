package cell

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func flushString(t *testing.T, d *Display) string {
	t.Helper()
	var b bytes.Buffer
	if err := d.Flush(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestDiffEmptyAndPlainText(t *testing.T) {
	d := NewDisplay(10, 3)
	if got := flushString(t, d); got != "" {
		t.Fatalf("empty flush %q", got)
	}
	d.SetString(0, 0, "Hi", Style{})
	if got := flushString(t, d); got != "Hi" {
		t.Fatalf("origin text %q", got)
	}
	if got := flushString(t, d); got != "" {
		t.Fatalf("unchanged flush %q", got)
	}
}

func TestDiffCursorAndPenGolden(t *testing.T) {
	d := NewDisplay(10, 3)
	d.SetString(0, 1, "Hi", Style{})
	if got, want := flushString(t, d), "\x1b[BHi"; got != want {
		t.Fatalf("down: got %q want %q", got, want)
	}

	d = NewDisplay(10, 2)
	d.SetCell(2, 0, 'B', Style{})
	if got, want := flushString(t, d), "\x1b[2CB"; got != want {
		t.Fatalf("forward: got %q want %q", got, want)
	}

	d = NewDisplay(10, 2)
	d.SetCell(0, 0, 'A', Style{}.WithAttr(Bold))
	if got, want := flushString(t, d), "\x1b[0;1mA"; got != want {
		t.Fatalf("bold: got %q want %q", got, want)
	}
	d.SetCell(1, 0, 'B', Style{}.WithAttr(Bold))
	if got, want := flushString(t, d), "B"; got != want {
		t.Fatalf("pen reuse: got %q want %q", got, want)
	}
	d.SetCell(2, 0, 'C', Style{})
	if got, want := flushString(t, d), "\x1b[0mC"; got != want {
		t.Fatalf("pen reset: got %q want %q", got, want)
	}
}

func TestDiffSkipsBlankThatIsAlreadyOnScreen(t *testing.T) {
	d := NewDisplay(10, 1)
	d.SetString(0, 0, "A B", Style{})
	if got, want := flushString(t, d), "A\x1b[CB"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestDiffWideGrapheme(t *testing.T) {
	d := NewDisplay(6, 1)
	d.SetString(0, 0, "あA", Style{})
	// あ is two columns; nothing is emitted for the continuation cell.
	if got, want := flushString(t, d), "あA"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := flushString(t, d); got != "" {
		t.Fatalf("second flush %q", got)
	}
	d.SetCell(0, 0, 'X', Style{})
	// The wide cluster's second column becomes a space; A stays.
	// Cursor was past the cluster, so the redraw starts with CR.
	if got, want := flushString(t, d), "\rX "; got != want {
		t.Fatalf("overwrite got %q want %q", got, want)
	}
}

func TestDiffZWJIsOneCluster(t *testing.T) {
	d := NewDisplay(4, 1)
	const family = "👨‍👩‍👧"
	d.SetString(0, 0, family, Style{})
	if got, want := flushString(t, d), family; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	// Two columns consumed, so a following ASCII lands at column 2.
	d.SetString(2, 0, "Z", Style{})
	if got, want := flushString(t, d), "Z"; got != want {
		t.Fatalf("follow got %q want %q", got, want)
	}
}

func TestDiffCodePointZWJIsSixColumns(t *testing.T) {
	d := NewDisplay(8, 1)
	d.SetGraphemeClustering(false)
	const family = "👨‍👩‍👧"
	d.SetString(0, 0, family, Style{})
	if got, want := flushString(t, d), family; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	// Six columns consumed, so a following ASCII lands at column 6.
	d.SetString(6, 0, "Z", Style{})
	if got, want := flushString(t, d), "Z"; got != want {
		t.Fatalf("follow got %q want %q", got, want)
	}
}

func TestWideRuneDoesNotFit(t *testing.T) {
	d := NewDisplay(1, 1)
	d.SetString(0, 0, "あ", Style{})
	if got := flushString(t, d); got != "" {
		t.Fatalf("clipped wide rune was drawn: %q", got)
	}
}

func TestDiffColorsGolden(t *testing.T) {
	d := NewDisplay(8, 1)
	d.SetCell(0, 0, 'R', Style{}.WithFG(Indexed(1)))
	d.SetCell(1, 0, 'G', Style{FG: RGB(0, 255, 0)})
	got := flushString(t, d)
	want := "\x1b[0;31mR\x1b[0;38;2;0;255;0mG"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestDiffEraseLineGolden(t *testing.T) {
	d := NewDisplay(6, 2)
	d.SetString(0, 0, "ab", Style{})
	d.SetString(0, 1, "cd", Style{})
	if got, want := flushString(t, d), "ab\r\x1b[Bcd"; got != want {
		t.Fatalf("draw: got %q want %q", got, want)
	}
	d.Clear()
	if got, want := flushString(t, d), "\r\x1b[A\x1b[K\x1b[B\x1b[K"; got != want {
		t.Fatalf("erase: got %q want %q", got, want)
	}
	if got := flushString(t, d); got != "" {
		t.Fatalf("third flush %q", got)
	}
}

func TestDiffLastColumnMarksCursorUnknown(t *testing.T) {
	d := NewDisplay(3, 2)
	d.SetString(0, 0, "ABC", Style{})
	if got, want := flushString(t, d), "ABC"; got != want {
		t.Fatalf("row: got %q want %q", got, want)
	}
	d.SetCell(0, 1, 'Z', Style{})
	// The last column arms pending wrap, so the next jump is absolute.
	if got, want := flushString(t, d), "\x1b[2;1HZ"; got != want {
		t.Fatalf("next row: got %q want %q", got, want)
	}
}

func TestDiffRelativeWhenNotAtLastColumn(t *testing.T) {
	d := NewDisplay(6, 2)
	d.SetString(0, 0, "AB", Style{})
	if got := flushString(t, d); got != "AB" {
		t.Fatalf("draw %q", got)
	}
	d.SetCell(0, 1, 'Z', Style{})
	if got, want := flushString(t, d), "\r\x1b[BZ"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestDiffResizeClearsAndRedraws(t *testing.T) {
	d := NewDisplay(10, 2)
	d.SetString(0, 0, "Z", Style{})
	if got := flushString(t, d); got != "Z" {
		t.Fatalf("draw %q", got)
	}
	if !d.Resize(8, 3) {
		t.Fatal("resize should report a change")
	}
	if d.Resize(8, 3) {
		t.Fatal("same size should not report a change")
	}
	w, h := d.Size()
	if w != 8 || h != 3 {
		t.Fatalf("size %dx%d", w, h)
	}
	if got, want := flushString(t, d), "\x1b[0m\x1b[2J\x1b[HZ"; got != want {
		t.Fatalf("redraw: got %q want %q", got, want)
	}
}

func TestDiffOneCellRewrite(t *testing.T) {
	d := NewDisplay(10, 1)
	d.SetString(0, 0, "ABC", Style{})
	if got := flushString(t, d); got != "ABC" {
		t.Fatalf("draw %q", got)
	}
	d.SetCell(2, 0, 'D', Style{})
	if got, want := flushString(t, d), "\x1b[DD"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestDiffWriteErrorRedrawsNextFlush(t *testing.T) {
	d := NewDisplay(5, 1)
	d.SetString(0, 0, "Hi", Style{})
	if err := d.Flush(errWriter{}); err == nil {
		t.Fatal("expected write error")
	}
	var b bytes.Buffer
	if err := d.Flush(&b); err != nil {
		t.Fatal(err)
	}
	if got, want := b.String(), "\x1b[0m\x1b[2J\x1b[HHi"; got != want {
		t.Fatalf("retry: got %q want %q", got, want)
	}
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) {
	return 0, errors.New("boom")
}

func TestDiffPartialWriteStillErrors(t *testing.T) {
	d := NewDisplay(4, 1)
	d.SetString(0, 0, "abcd", Style{})
	w := &shortWriter{n: 2}
	err := d.Flush(w)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("got %v", err)
	}
}

type shortWriter struct{ n int }

func (w *shortWriter) Write(p []byte) (int, error) {
	if w.n <= 0 {
		return 0, io.ErrShortWrite
	}
	n := w.n
	if n > len(p) {
		n = len(p)
	}
	w.n = 0
	return n, nil
}

func BenchmarkFlushSparse(b *testing.B) {
	d := NewDisplay(80, 24)
	d.SetString(0, 0, "hello", Style{})
	var buf bytes.Buffer
	if err := d.Flush(&buf); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		d.SetCell(10, 10, rune('A'+(i%26)), Style{})
		if err := d.Flush(&buf); err != nil {
			b.Fatal(err)
		}
	}
}
