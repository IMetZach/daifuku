package main

import (
	"io"
	"os"

	"github.com/IMetZach/daifuku"
	"github.com/rivo/uniseg"
)

// runDecode rebuilds the visible text daifuku wrote. Column advance uses
// the same mode the screen used, so later ASCII lands on the cells the
// diff addressed. cluster is false for terminals that measure each code
// point. It does not ask the terminal how wide those graphemes were.
func runDecode(path string, out io.Writer, cluster bool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := newGrid(250, 80)
	s.cluster = cluster
	s.play(b)
	_, err = io.WriteString(out, s.String())
	return err
}

type grid struct {
	w, h    int
	cell    [][]string
	x, y    int
	cluster bool
}

func newGrid(w, h int) *grid {
	g := &grid{w: w, h: h, cell: make([][]string, h)}
	for y := 0; y < h; y++ {
		g.cell[y] = make([]string, w)
		for x := 0; x < w; x++ {
			g.cell[y][x] = " "
		}
	}
	return g
}

func (g *grid) String() string {
	var b []byte
	for y := 0; y < g.h; y++ {
		end := g.w
		for end > 0 && (g.cell[y][end-1] == " " || g.cell[y][end-1] == "") {
			end--
		}
		for x := 0; x < end; x++ {
			b = append(b, g.cell[y][x]...)
		}
		b = append(b, '\n')
	}
	return string(b)
}

func (g *grid) play(in []byte) {
	i := 0
	for i < len(in) {
		c := in[i]
		switch {
		case c == 0x1b:
			i = g.escape(in, i+1)
		case c == '\r':
			g.x = 0
			i++
		case c == '\n':
			g.y++
			i++
		case c == '\b':
			if g.x > 0 {
				g.x--
			}
			i++
		case c == '\t':
			g.x = (g.x + 8) &^ 7
			i++
		case c < 0x20 || c == 0x7f:
			i++
		default:
			j := i
			for j < len(in) && in[j] >= 0x20 && in[j] != 0x7f {
				j++
			}
			g.writeText(string(in[i:j]))
			i = j
		}
	}
}

func (g *grid) escape(in []byte, i int) int {
	if i >= len(in) {
		return i
	}
	switch in[i] {
	case '[':
		return g.csi(in, i+1)
	case ']':
		return g.untilST(in, i+1)
	case 'P', 'X', '^', '_':
		return g.untilST(in, i+1)
	default:
		return i + 1
	}
}

func (g *grid) untilST(in []byte, i int) int {
	for i < len(in) {
		if in[i] == 0x07 {
			return i + 1
		}
		if in[i] == 0x1b && i+1 < len(in) && in[i+1] == '\\' {
			return i + 2
		}
		i++
	}
	return i
}

func (g *grid) csi(in []byte, i int) int {
	start := i
	for i < len(in) {
		c := in[i]
		if c >= 0x40 && c <= 0x7e {
			g.dispatchCSI(string(in[start:i]), c)
			return i + 1
		}
		i++
	}
	return i
}

func (g *grid) dispatchCSI(params string, final byte) {
	if len(params) > 0 && (params[0] == '?' || params[0] == '>' || params[0] == '=') {
		return
	}
	p := splitParams(params)
	n := func(i, def int) int {
		if i >= len(p) || p[i] == 0 {
			return def
		}
		return p[i]
	}
	switch final {
	case 'H', 'f':
		g.y = n(0, 1) - 1
		g.x = n(1, 1) - 1
	case 'A':
		g.y -= n(0, 1)
	case 'B':
		g.y += n(0, 1)
	case 'C':
		g.x += n(0, 1)
	case 'D':
		g.x -= n(0, 1)
	case 'G':
		g.x = n(0, 1) - 1
	case 'd':
		g.y = n(0, 1) - 1
	case 'J':
		switch n(0, 0) {
		case 2, 3:
			g.clearAll()
		case 1:
			g.clearTo(0, 0, g.x, g.y)
		default:
			g.clearTo(g.x, g.y, g.w-1, g.h-1)
		}
	case 'K':
		switch n(0, 0) {
		case 2:
			g.clearLine(g.y, 0, g.w)
		case 1:
			g.clearLine(g.y, 0, g.x+1)
		default:
			g.clearLine(g.y, g.x, g.w)
		}
	}
	g.clip()
}

func splitParams(s string) []int {
	if s == "" {
		return nil
	}
	var out []int
	n := 0
	any := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			n = n*10 + int(c-'0')
			any = true
		case c == ';' || c == ':':
			if !any {
				out = append(out, 0)
			} else {
				out = append(out, n)
			}
			n = 0
			any = false
		default:
			// Intermediate bytes are not parameters.
		}
	}
	if any {
		out = append(out, n)
	} else if len(s) > 0 && (s[len(s)-1] == ';' || s[len(s)-1] == ':') {
		out = append(out, 0)
	}
	return out
}

func (g *grid) clip() {
	if g.x < 0 {
		g.x = 0
	}
	if g.y < 0 {
		g.y = 0
	}
	if g.x > g.w {
		g.x = g.w
	}
	if g.y > g.h-1 {
		g.y = g.h - 1
	}
}

func (g *grid) clearAll() {
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			g.cell[y][x] = " "
		}
	}
}

func (g *grid) clearLine(y, x0, x1 int) {
	if y < 0 || y >= g.h {
		return
	}
	if x0 < 0 {
		x0 = 0
	}
	if x1 > g.w {
		x1 = g.w
	}
	for x := x0; x < x1; x++ {
		g.cell[y][x] = " "
	}
}

func (g *grid) clearTo(x0, y0, x1, y1 int) {
	if y0 < 0 {
		y0 = 0
	}
	for y := y0; y <= y1 && y < g.h; y++ {
		a, b := 0, g.w
		if y == y0 {
			a = x0
		}
		if y == y1 {
			b = x1 + 1
		}
		g.clearLine(y, a, b)
	}
}

func (g *grid) writeText(text string) {
	if g.cluster {
		state := -1
		rest := text
		for len(rest) > 0 {
			cluster, next, _, nextState := uniseg.StepString(rest, state)
			rest = next
			state = nextState
			if cluster == "" {
				break
			}
			g.put(cluster, daifuku.Columns(cluster, true))
		}
		return
	}
	pending := ""
	pendingW := 0
	flush := func() {
		if pending == "" {
			return
		}
		g.put(pending, pendingW)
		pending = ""
		pendingW = 0
	}
	for _, r := range text {
		w := daifuku.Columns(string(r), false)
		if w == 0 && pending != "" {
			pending += string(r)
			continue
		}
		flush()
		pending = string(r)
		pendingW = w
	}
	flush()
}

func (g *grid) put(text string, w int) {
	if g.y >= 0 && g.y < g.h && g.x >= 0 && g.x < g.w {
		g.cell[g.y][g.x] = text
		for i := 1; i < w && g.x+i < g.w; i++ {
			g.cell[g.y][g.x+i] = ""
		}
	}
	if w > 0 {
		g.x += w
	}
}
