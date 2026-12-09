// Probe is the measurement half of the real-terminal matrix.
// width: cursor-position reports for the examples/unicode samples.
// fill: a full-screen red background so a screenshot can see color.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/IMetZach/daifuku"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: probe width <out.json> | probe fill | probe graphics <out.json>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "width":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "usage: probe width <out.json>")
			os.Exit(2)
		}
		if err := runWidth(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "width: %v\n", err)
			os.Exit(1)
		}
	case "fill":
		if err := runFill(); err != nil {
			fmt.Fprintf(os.Stderr, "fill: %v\n", err)
			os.Exit(1)
		}
	case "graphics":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "usage: probe graphics <out.json>")
			os.Exit(2)
		}
		if err := runGraphics(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "graphics: %v\n", err)
			os.Exit(1)
		}
	case "decode":
		if len(os.Args) != 4 || (os.Args[3] != "cluster" && os.Args[3] != "codepoints") {
			fmt.Fprintln(os.Stderr, "usage: probe decode <typescript> cluster|codepoints")
			os.Exit(2)
		}
		if err := runDecode(os.Args[2], os.Stdout, os.Args[3] == "cluster"); err != nil {
			fmt.Fprintf(os.Stderr, "decode: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown mode %q\n", os.Args[1])
		os.Exit(2)
	}
}

type widthRow struct {
	Name   string `json:"name"`
	Sample string `json:"sample"`
	Want   int    `json:"want"`
	Got    int    `json:"got"`
	Raw    string `json:"raw"`
	OK     bool   `json:"ok"`
	Err    string `json:"err,omitempty"`
}

func runWidth(outPath string) error {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		writeWidth(outPath, []widthRow{{Name: "setup", Err: err.Error()}})
		return err
	}
	defer term.Restore(fd, old)

	// Same 80ms budget Open uses. A set reply turns clustering on.
	// Silence leaves the profile default. Poll, because a tty read
	// deadline is not reliable on every pty.
	os.Stdout.WriteString("\x1b[?2027$p")
	_ = os.Stdout.Sync()
	reply := readBudget(fd, 80*time.Millisecond)
	cluster := daifuku.DetectClustering(os.Environ(), os.Getenv("DAIFUKU_PROFILE"), reply)

	samples := []struct {
		name string
		text string
	}{
		{"ascii", "A"},
		{"cjk", "あ"},
		{"cjk-run", "日本語"},
		{"precomposed", "café"},
		{"combining", "e\u0301"},
		{"emoji", "😀"},
		{"zwj", "👨‍👩‍👧"},
	}

	in := os.Stdin
	var rows []widthRow
	// Hide the cursor and start from a known cell. No alternate screen:
	// the report is the primary screen's cursor.
	os.Stdout.WriteString("\x1b[?25l\x1b[H\x1b[2J")
	for i, s := range samples {
		fmt.Fprintf(os.Stdout, "\x1b[%d;1H\x1b[2K", i+1)
		os.Stdout.WriteString(s.text)
		os.Stdout.WriteString("\x1b[6n")
		_ = os.Stdout.Sync()
		raw, col, rerr := readCPR(in, 900*time.Millisecond)
		want := daifuku.Columns(s.text, cluster)
		got := -1
		if rerr == nil {
			got = col - 1
		}
		row := widthRow{
			Name:   s.name,
			Sample: s.text,
			Want:   want,
			Got:    got,
			Raw:    raw,
			OK:     rerr == nil && got == want,
		}
		if rerr != nil {
			row.Err = rerr.Error()
		} else if got != want {
			row.Err = fmt.Sprintf("cursor advanced %d columns, daifuku width %d", got, want)
		}
		rows = append(rows, row)
	}
	os.Stdout.WriteString("\x1b[?25h")
	return writeWidth(outPath, rows)
}

func writeWidth(path string, rows []widthRow) error {
	b, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

func readCPR(in *os.File, budget time.Duration) (string, int, error) {
	var buf []byte
	tmp := make([]byte, 128)
	deadline := time.Now().Add(budget)
	for time.Now().Before(deadline) {
		_ = in.SetReadDeadline(time.Now().Add(120 * time.Millisecond))
		n, err := in.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if col, ok := parseCPR(buf); ok {
				return strconv.Quote(string(buf)), col, nil
			}
		}
		if err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
			// A closed tty ends the probe; keep what we have.
			if len(buf) > 0 {
				break
			}
		}
	}
	return strconv.Quote(string(buf)), -1, fmt.Errorf("timeout waiting for CPR, got %s", strconv.Quote(string(buf)))
}

// parseCPR accepts CSI row ; col R, including a trailing page parameter.
func parseCPR(buf []byte) (int, bool) {
	// Use the last complete report in the buffer.
	idx := bytes.LastIndex(buf, []byte("\x1b["))
	if idx < 0 {
		return 0, false
	}
	body := buf[idx+2:]
	end := bytes.IndexByte(body, 'R')
	if end < 0 {
		return 0, false
	}
	parts := bytes.Split(body[:end], []byte(";"))
	if len(parts) < 2 {
		return 0, false
	}
	// row ; col, or row ; col ; page
	colPart := parts[1]
	col, err := strconv.Atoi(string(colPart))
	if err != nil || col < 1 {
		return 0, false
	}
	return col, true
}

type graphicsReport struct {
	Name         string `json:"name"`
	Graphics     string `json:"graphics"`
	Passthrough  bool   `json:"passthrough"`
	Placeholders bool   `json:"placeholders"`
	CellW        int    `json:"cell_width_px"`
	CellH        int    `json:"cell_height_px"`
	CellKnown    bool   `json:"cell_known"`
	Placed       bool   `json:"placed"`
	// Fallback is true when the probe drew half-block text because no
	// pixel protocol was selected.
	Fallback bool   `json:"fallback"`
	Err      string `json:"err,omitempty"`
}

func runGraphics(path string) error {
	scr, err := daifuku.Open()
	if err != nil {
		return writeGraphics(path, graphicsReport{Err: err.Error()})
	}
	defer scr.Close()
	info := scr.Info()
	cw, ch, known := scr.CellPixels()
	rec := graphicsReport{
		Name:         info.Name,
		Graphics:     info.Graphics.String(),
		Passthrough:  info.GraphicsPassthrough,
		Placeholders: info.GraphicsPlaceholders,
		CellW:        cw,
		CellH:        ch,
		CellKnown:    known,
	}
	if info.Graphics != daifuku.GraphicsNone {
		// A solid red rectangle large enough to see in a screenshot.
		const pw, ph = 64, 32
		pix := bytes.Repeat([]byte{255, 0, 0, 255}, pw*ph)
		_, err := scr.Root().PutImage(daifuku.Image{
			X: 2, Y: 2, Columns: 10, Rows: 6,
			PixW: pw, PixH: ph, Pixels: pix,
		})
		if err != nil {
			rec.Err = err.Error()
		} else {
			rec.Placed = true
		}
	} else {
		// Half blocks: red over blue. A screenshot of a text fallback
		// has both colors. A placed image is red only.
		st := daifuku.Style{}.WithFG(daifuku.RGB(255, 0, 0)).WithBG(daifuku.RGB(0, 0, 255))
		for y := 2; y < 8; y++ {
			for x := 2; x < 16; x++ {
				scr.SetCell(x, y, '▀', st)
			}
		}
		rec.Fallback = true
	}
	if rec.Err == "" {
		if err := scr.Flush(); err != nil {
			rec.Err = err.Error()
			rec.Placed = false
		}
	}
	if err := writeGraphics(path, rec); err != nil {
		return err
	}
	// Stay up so the matrix can screenshot the window before Close.
	time.Sleep(8 * time.Second)
	return nil
}

func writeGraphics(path string, rec graphicsReport) error {
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

func runFill() error {
	scr, err := daifuku.Open()
	if err != nil {
		return err
	}
	defer scr.Close()
	w, h := scr.Size()
	// A glyph, not a space, so a terminal dump still has a cell to attach
	// the color to. Foreground and background are the same red.
	red := daifuku.Style{}.WithFG(daifuku.RGB(255, 0, 0)).WithBG(daifuku.RGB(255, 0, 0))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			scr.SetCell(x, y, '#', red)
		}
	}
	if err := scr.Flush(); err != nil {
		return err
	}
	deadline := time.After(20 * time.Second)
	for {
		select {
		case <-deadline:
			return nil
		case ev, ok := <-scr.Events():
			if !ok {
				return nil
			}
			if key, ok := ev.(daifuku.KeyEvent); ok && key.Key.Rune == 'q' && key.Key.Mod == 0 {
				return nil
			}
		}
	}
}
