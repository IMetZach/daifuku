package widgets

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func openWidgets(t *testing.T, w, h int, mouse bool) (*daifuku.Screen, *daifuku.Plane, *bytes.Buffer) {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pr.Close()
		pw.Close()
	})
	var out bytes.Buffer
	opts := []daifuku.Option{
		daifuku.WithInput(pr),
		daifuku.WithOutput(&out),
		daifuku.WithSize(w, h),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
	}
	if mouse {
		opts = append(opts, daifuku.WithMouse(daifuku.MouseButtons))
	}
	scr, err := daifuku.Open(opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { scr.Close() })
	p := scr.NewPlane(0, 0, w, h)
	if p == nil {
		t.Fatal("nil plane")
	}
	return scr, p, &out
}

func flushContains(t *testing.T, scr *daifuku.Screen, out *bytes.Buffer, text string) {
	t.Helper()
	if err := scr.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), text) {
		t.Fatalf("off-screen buffer missing %q", text)
	}
}

func planeRow(p *daifuku.Plane, y int) string {
	w, h := p.Size()
	if y < 0 || y >= h {
		return ""
	}
	var b strings.Builder
	for x := 0; x < w; {
		c, ok := p.Cell(x, y)
		if !ok {
			break
		}
		if c.Drawn && c.Text != "" {
			b.WriteString(c.Text)
		} else {
			b.WriteByte(' ')
		}
		step := c.Width
		if step < 1 {
			step = 1
		}
		x += step
	}
	return b.String()
}

func planeText(p *daifuku.Plane) string {
	_, h := p.Size()
	var b strings.Builder
	for y := 0; y < h; y++ {
		b.WriteString(strings.TrimRight(planeRow(p, y), " "))
		b.WriteByte('\n')
	}
	return b.String()
}

func keyCode(c daifuku.KeyCode) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: c}}
}

func keyRune(r rune, mod daifuku.Mod) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: r, Mod: mod}}
}

func mouseAt(x, y int, btn daifuku.MouseButton, act daifuku.MouseAction) daifuku.MouseEvent {
	return daifuku.MouseEvent{X: x, Y: y, Button: btn, Action: act}
}
